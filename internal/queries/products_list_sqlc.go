//go:build sqlc

package queries

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/dure-one/dure-mycart/internal/models"
	pggen "github.com/dure-one/dure-mycart/internal/queries/sqlcgen/postgres"
	sqlitegen "github.com/dure-one/dure-mycart/internal/queries/sqlcgen/sqlite"
)

// ListProducts retrieves a list of products from the database.
// If cartID is provided, it will also include digital products that were purchased in that cart.
// categoryID, attrFilters, and customCatID are accepted for API compatibility but not applied in the sqlc path.
func (q *ProductQueries) ListProducts(ctx context.Context, private bool, limit, offset int, cartID, categoryID string, attrFilters [][2]string, customCatID string, idList ...models.CartProduct) (*models.Products, error) {
	currency, err := NewBase(q.DB).GetSettingByKey(ctx, "currency")
	if err != nil {
		return nil, err
	}

	products := &models.Products{
		Currency: currency["currency"].Value.(string),
		Products: []models.Product{},
	}

	ids := make([]string, 0, len(idList))
	for _, item := range idList {
		ids = append(ids, item.ProductID)
	}
	allIDs := len(ids) == 0
	idsJSON, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}

	lim, off := pageBounds(limit, offset)
	params := pggen.ListProductsParams{
		Private: private, CartID: cartID, AllIds: allIDs, Ids: idsJSON, Lim: pgLimit(lim), Off: off,
	}
	rows, err := pick(q.DB, q.DB,
		func(g *pggen.Queries) ([]pggen.ListProductsRow, error) { return g.ListProducts(ctx, params) },
		func(g *sqlitegen.Queries) ([]pggen.ListProductsRow, error) {
			r, err := g.ListProducts(ctx, sqlitegen.ListProductsParams{
				Private: private, CartID: cartID, AllIds: allIDs, Ids: string(idsJSON), Lim: lim, Off: off,
			})
			return convertAll(r, err, func(x sqlitegen.ListProductsRow) pggen.ListProductsRow { return pggen.ListProductsRow(x) })
		})
	if err != nil {
		return nil, err
	}

	for _, r := range rows {
		product, err := productFromListRow(r, private)
		if err != nil {
			return nil, err
		}
		products.Products = append(products.Products, product)
	}

	total, err := pick(q.DB, q.DB,
		func(g *pggen.Queries) (int64, error) {
			return g.CountListedProducts(ctx, pggen.CountListedProductsParams{
				Private: private, CartID: cartID, AllIds: allIDs, Ids: idsJSON,
			})
		},
		func(g *sqlitegen.Queries) (int64, error) {
			return g.CountListedProducts(ctx, sqlitegen.CountListedProductsParams{
				Private: private, CartID: cartID, AllIds: allIDs, Ids: string(idsJSON),
			})
		})
	if err != nil {
		return nil, err
	}
	products.Total = int(total)

	return products, nil
}

// ListProductCategoryIDs returns distinct category_ids of active products.
func (q *ProductQueries) ListProductCategoryIDs(ctx context.Context) ([]string, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT DISTINCT category_id FROM product WHERE active = TRUE AND category_id != ''
		AND NOT EXISTS (SELECT 1 FROM hidden_category hc WHERE hc.category_id = product.category_system_id OR hc.category_id = product.category_id)`)
	if err != nil {
		return nil, fmt.Errorf("list product category ids: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan category id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ListProductCustomCategorySystemIDs returns distinct category_system_ids of active products.
func (q *ProductQueries) ListProductCustomCategorySystemIDs(ctx context.Context) ([]string, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT DISTINCT category_system_id FROM product WHERE active = TRUE AND category_system_id != ''
		AND NOT EXISTS (SELECT 1 FROM hidden_category hc WHERE hc.category_id = product.category_system_id)`)
	if err != nil {
		return nil, fmt.Errorf("list product custom category system ids: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan category system id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ListProductFilters returns filterable attributes (show_filter=true) with their available values across active products.
func (q *ProductQueries) ListProductFilters(ctx context.Context) ([]models.ProductFilterDef, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT attribute FROM product WHERE active = TRUE AND attribute != '' AND attribute != '[]'`)
	if err != nil {
		return nil, fmt.Errorf("list product filters: %w", err)
	}
	defer func() { _ = rows.Close() }()

	type handleEntry struct {
		title  string
		values map[string]struct{}
	}
	seen := map[string]*handleEntry{}
	var order []string

	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan attribute: %w", err)
		}
		var attrs []models.ProductAttribute
		if err := json.Unmarshal([]byte(raw), &attrs); err != nil {
			continue
		}
		for _, a := range attrs {
			if !a.ShowFilter || a.Handle == "" {
				continue
			}
			if _, ok := seen[a.Handle]; !ok {
				seen[a.Handle] = &handleEntry{title: a.Title, values: map[string]struct{}{}}
				order = append(order, a.Handle)
			}
			if a.Value != "" {
				seen[a.Handle].values[a.Value] = struct{}{}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list product filters rows: %w", err)
	}

	result := make([]models.ProductFilterDef, 0, len(order))
	for _, h := range order {
		e := seen[h]
		vals := make([]string, 0, len(e.values))
		for v := range e.values {
			vals = append(vals, v)
		}
		result = append(result, models.ProductFilterDef{Handle: h, Title: e.title, Values: vals})
	}
	return result, nil
}

// productFromListRow maps one row of the product listing. An empty image or
// variants column is the aggregate's NULL (see product.sql).
func productFromListRow(r pggen.ListProductsRow, private bool) (models.Product, error) {
	product := models.Product{
		Name:        r.Name,
		Brief:       r.Brief,
		Slug:        r.Slug,
		Amount:      int(r.Amount),
		Quantity:    int(r.Quantity),
		HasVariants: r.HasVariants,
		Active:      r.Active,
	}
	product.ID, product.Created = r.ID, r.Created

	if r.Image != "" {
		if err := decodeFiles(r.Image, &product.Images); err != nil {
			return models.Product{}, err
		}
	}
	if r.Variants != "" {
		if err := decodeVariants(r.Variants, &product.Variants); err != nil {
			return models.Product{}, err
		}
	}

	product.Digital.Type = r.Digital.String
	if private && r.Digital.Valid {
		product.Digital.Filled = r.DigitalFilled
	}

	product.CategoryID = r.CategoryID
	product.CategoryPath = r.CategoryPath

	if r.ScheduleConfig.Valid && r.ScheduleConfig.String != "" {
		cfg := &models.ScheduleConfig{}
		if err := json.Unmarshal([]byte(r.ScheduleConfig.String), cfg); err != nil {
			log.Printf("warn: decode schedule_config for product %s: %v", product.ID, err)
		} else {
			product.ScheduleConfig = cfg
		}
	}

	return product, nil
}

package csvimport

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/pkg/security"
)

// Querier is the database surface CSVImporter needs. It is declared here, on
// the consumer side, so this package does not depend on the storage layer and
// stays usable with any handle that rebinds placeholders for its dialect.
type Querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// ImageUploadFn uploads an image referenced by origURL to external storage and
// returns the public URL the image is now reachable at. When nil, the original
// URL is kept as-is in the database.
type ImageUploadFn func(ctx context.Context, origURL string) (string, error)

// CSVImporter handles CSV import operations
type CSVImporter struct {
	db       Querier
	s3Upload ImageUploadFn
}

// NewCSVImporter creates a new CSV importer
func NewCSVImporter(db Querier) *CSVImporter {
	return &CSVImporter{db: db}
}

// WithS3Uploader attaches an image uploader used during Import. The returned
// importer is the same value with the uploader set.
func (c *CSVImporter) WithS3Uploader(fn ImageUploadFn) *CSVImporter {
	c.s3Upload = fn
	return c
}

// Required CSV columns
var requiredColumns = []string{"name", "slug", "amount", "digital"}

// ValidateAndPreview parses CSV and returns preview without importing
func (c *CSVImporter) ValidateAndPreview(file io.Reader) (*ImportResult, []models.Product, error) {
	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	headerMap, err := readHeaderMap(reader)
	if err != nil {
		return nil, nil, err
	}

	result := &ImportResult{}
	products := []models.Product{}

	lineNum := 2 // Start from 2 (1 is header)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, Error{
				Line:    lineNum,
				Message: fmt.Sprintf("CSV parse error: %v", err),
			})
			lineNum++
			continue
		}

		if product, ok := c.previewRecord(record, headerMap, lineNum, result); ok {
			products = append(products, product)
		}

		lineNum++
	}

	result.TotalRows = lineNum - 2
	return result, products, nil
}

// readHeaderMap reads the header row and maps column names to their index,
// refusing a file that lacks a required column.
func readHeaderMap(reader *csv.Reader) (map[string]int, error) {
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	headerMap := make(map[string]int)
	for i, col := range header {
		headerMap[col] = i
	}

	for _, req := range requiredColumns {
		if _, exists := headerMap[req]; !exists {
			return nil, fmt.Errorf("missing required column: %s", req)
		}
	}
	return headerMap, nil
}

// previewRecord parses one CSV row and counts it in result. It reports false when
// the row did not parse and so is not part of the preview.
func (c *CSVImporter) previewRecord(record []string, headerMap map[string]int, lineNum int, result *ImportResult) (models.Product, bool) {
	product, err := c.parseProduct(record, headerMap)
	if err != nil {
		result.Errors = append(result.Errors, Error{
			Line:    lineNum,
			Message: err.Error(),
		})
		result.Skipped++
		return product, false
	}

	// Check if product exists
	exists, err := c.productExists(context.Background(), product.Slug)
	if err != nil {
		result.Errors = append(result.Errors, Error{
			Line:    lineNum,
			Message: fmt.Sprintf("database error: %v", err),
		})
	} else if exists {
		result.ToUpdate++
	} else {
		result.ToAdd++
	}
	return product, true
}

// productExists checks if a product with the given slug exists
func (c *CSVImporter) productExists(ctx context.Context, slug string) (bool, error) {
	var count int
	err := c.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM product WHERE slug = ?", slug).Scan(&count)
	return count > 0, err
}

// Import executes the import operation
func (c *CSVImporter) Import(ctx context.Context, products []models.Product) (*ImportResult, error) {
	result := &ImportResult{}

	for _, product := range products {
		exists, err := c.productExists(ctx, product.Slug)
		if err != nil {
			result.Errors = append(result.Errors, Error{
				Message: fmt.Sprintf("Failed to check %s: %v", product.Slug, err),
			})
			continue
		}

		if exists {
			// Update logic would go here - for now, skip
			result.Skipped++
		} else {
			catID := c.ensureCategory(ctx, &product)

			schedJSON := sql.NullString{}
			if product.ScheduleConfig != nil {
				if b, err2 := json.Marshal(product.ScheduleConfig); err2 == nil {
					schedJSON = sql.NullString{String: string(b), Valid: true}
				}
			}

			catIDNull := sql.NullString{String: catID, Valid: catID != ""}
			catPathNull := sql.NullString{String: product.CategoryPath, Valid: product.CategoryPath != ""}
			catSysNull := sql.NullString{}
			if product.CategorySystemID != nil {
				catSysNull = sql.NullString{String: *product.CategorySystemID, Valid: true}
			}

			query := `INSERT INTO product (id, name, slug, "desc", amount, quantity, digital, active, deleted, category_id, category_path, category_system_id, schedule_config)
			          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
			_, err = c.db.ExecContext(ctx, query,
				product.ID, product.Name, product.Slug, product.Description,
				product.Amount, product.Quantity, product.Digital.Type, product.Active, false,
				catIDNull, catPathNull, catSysNull, schedJSON)

			if err != nil {
				result.Errors = append(result.Errors, Error{
					Message: fmt.Sprintf("Failed to insert %s: %v", product.Slug, err),
				})
			} else {
				result.Imported++
				c.insertImages(ctx, product)
			}
		}
	}

	result.TotalRows = len(products)
	return result, nil
}

// ensureCategory finds or creates the category path under the given system name/ID.
// It updates product.CategorySystemID to the resolved system ID and returns the leaf category ID.
func (c *CSVImporter) ensureCategory(ctx context.Context, product *models.Product) string {
	if product.CategoryPath == "" || product.CategorySystemID == nil || *product.CategorySystemID == "" {
		return ""
	}
	systemKey := *product.CategorySystemID

	// Find system by ID first, then by name
	var systemID string
	if err := c.db.QueryRowContext(ctx, `SELECT id FROM category_system WHERE id = ?`, systemKey).Scan(&systemID); err != nil {
		if err2 := c.db.QueryRowContext(ctx, `SELECT id FROM category_system WHERE name = ?`, systemKey).Scan(&systemID); err2 != nil {
			// Create new system
			systemID = security.RandomString()
			if _, err3 := c.db.ExecContext(ctx, `INSERT INTO category_system (id, name, is_shopify) VALUES (?, ?, 0)`, systemID, systemKey); err3 != nil {
				return ""
			}
		}
	}
	// Update product's CategorySystemID to the resolved ID
	product.CategorySystemID = &systemID

	// Walk path segments, find or create each node
	parts := strings.Split(product.CategoryPath, " > ")
	var parentID string
	var categoryID string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		var id string
		var scanErr error
		if parentID == "" {
			scanErr = c.db.QueryRowContext(ctx,
				`SELECT id FROM category WHERE system_id = ? AND parent_id IS NULL AND name = ?`,
				systemID, part).Scan(&id)
		} else {
			scanErr = c.db.QueryRowContext(ctx,
				`SELECT id FROM category WHERE system_id = ? AND parent_id = ? AND name = ?`,
				systemID, parentID, part).Scan(&id)
		}
		if scanErr != nil {
			id = security.RandomString()
			var execErr error
			if parentID == "" {
				_, execErr = c.db.ExecContext(ctx,
					`INSERT INTO category (id, system_id, parent_id, name) VALUES (?, ?, NULL, ?)`,
					id, systemID, part)
			} else {
				_, execErr = c.db.ExecContext(ctx,
					`INSERT INTO category (id, system_id, parent_id, name) VALUES (?, ?, ?, ?)`,
					id, systemID, parentID, part)
			}
			if execErr != nil {
				return ""
			}
		}
		categoryID = id
		parentID = id
	}
	return categoryID
}

// insertImages stores product images in product_image. When s3Upload is set
// and the orig_name looks like a URL, the image is uploaded to S3 first and
// the returned public URL replaces the original URL.
func (c *CSVImporter) insertImages(ctx context.Context, product models.Product) {
	const q = `INSERT INTO product_image (id, product_id, name, ext, orig_name) VALUES (?, ?, ?, ?, ?)`
	for _, img := range product.Images {
		dest := img.OrigName
		isURL := strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://")
		if c.s3Upload != nil && isURL {
			if url, err := c.s3Upload(ctx, dest); err == nil {
				dest = url
			}
		}
		_, _ = c.db.ExecContext(ctx, q, img.ID, product.ID, img.Name, img.Ext, dest)
	}
}

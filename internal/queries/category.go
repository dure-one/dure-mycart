package queries

import (
	"context"
	"database/sql"
	"strings"

	"github.com/dure-one/dure-mycart/internal/database"
	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/pkg/security"
)

// GetHiddenCategories returns all category IDs marked as hidden from the public site.
func (q *CategoryQueries) GetHiddenCategories(ctx context.Context) ([]string, error) {
	rows, err := q.DB.QueryContext(ctx, `SELECT category_id FROM hidden_category ORDER BY category_id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// SetCategoryHidden adds or removes a category ID from the hidden_category table.
func (q *CategoryQueries) SetCategoryHidden(ctx context.Context, categoryID string, hidden bool) error {
	if hidden {
		_, err := q.DB.ExecContext(ctx,
			`INSERT INTO hidden_category (category_id) VALUES (?) ON CONFLICT (category_id) DO NOTHING`,
			categoryID)
		return err
	}
	_, err := q.DB.ExecContext(ctx, `DELETE FROM hidden_category WHERE category_id = ?`, categoryID)
	return err
}

// CategoryQueries holds a dialect-aware database handle for category operations.
type CategoryQueries struct {
	DB *database.Conn
}

// ListCategorySystems returns all category systems.
func (q *CategoryQueries) ListCategorySystems(ctx context.Context) ([]models.CategorySystem, error) {
	rows, err := q.DB.QueryContext(ctx, `SELECT id, name, is_shopify FROM category_system ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var systems []models.CategorySystem
	for rows.Next() {
		var s models.CategorySystem
		if err := rows.Scan(&s.ID, &s.Name, &s.IsShopify); err != nil {
			return nil, err
		}
		systems = append(systems, s)
	}
	return systems, rows.Err()
}

// AddCategorySystem creates a new category system.
func (q *CategoryQueries) AddCategorySystem(ctx context.Context, name string) (*models.CategorySystem, error) {
	id := security.RandomString()
	_, err := q.DB.ExecContext(ctx,
		`INSERT INTO category_system (id, name, is_shopify) VALUES (?, ?, FALSE)`, id, name,
	)
	if err != nil {
		return nil, err
	}
	return &models.CategorySystem{ID: id, Name: name, IsShopify: false}, nil
}

// DeleteCategorySystem removes a category system (cascades to categories).
// Returns false if the system is the Shopify system (protected).
func (q *CategoryQueries) DeleteCategorySystem(ctx context.Context, id string) (bool, error) {
	var isShopify bool
	err := q.DB.QueryRowContext(ctx, `SELECT is_shopify FROM category_system WHERE id = ?`, id).Scan(&isShopify)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	if isShopify {
		return false, nil
	}
	_, err = q.DB.ExecContext(ctx, `DELETE FROM category_system WHERE id = ?`, id)
	return err == nil, err
}

// ListSiteCustomCategorySystems returns non-Shopify systems that have active products, with their category tree pruned to categories that have products.
func (q *CategoryQueries) ListSiteCustomCategorySystems(ctx context.Context) ([]models.CategorySystemWithCategories, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT id, name FROM category_system WHERE is_shopify = FALSE AND id NOT IN (SELECT category_id FROM hidden_category) AND id IN (SELECT DISTINCT category_system_id FROM product WHERE active = TRUE AND category_system_id IS NOT NULL) ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var systems []models.CategorySystemWithCategories
	for rows.Next() {
		var s models.CategorySystemWithCategories
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		systems = append(systems, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i, s := range systems {
		tree, err := listCategoryTree(ctx, q.DB, s.ID)
		if err != nil {
			return nil, err
		}
		activePaths, err := activeCustomCategoryPaths(ctx, q.DB, s.ID)
		if err != nil {
			return nil, err
		}
		systems[i].Categories = pruneInactiveCategoryTree(tree, activePaths)
	}
	return systems, nil
}

func activeCustomCategoryPaths(ctx context.Context, db *database.Conn, systemID string) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT DISTINCT custom_category_path FROM product WHERE active = TRUE AND category_system_id = ? AND custom_category_path != ''`,
		systemID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	paths := make(map[string]bool)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		paths[p] = true
	}
	return paths, rows.Err()
}

func pruneInactiveCategoryTree(cats []models.Category, activePaths map[string]bool) []models.Category {
	var result []models.Category
	for _, cat := range cats {
		children := pruneInactiveCategoryTree(cat.Children, activePaths)
		active := len(children) > 0
		if !active {
			for p := range activePaths {
				if p == cat.ID || strings.HasPrefix(p, cat.ID+" > ") {
					active = true
					break
				}
			}
		}
		if active {
			cat.Children = children
			result = append(result, cat)
		}
	}
	return result
}

// CategoryAncestorPath returns the ancestor chain as "root > ... > id" for the given category ID.
// Returns "" if the ID is empty or not found.
func (q *CategoryQueries) CategoryAncestorPath(ctx context.Context, id string) (string, error) {
	return categoryAncestorPath(ctx, q.DB, id)
}

// ListCategories returns top-level categories (parent_id IS NULL) for a system.
func (q *CategoryQueries) ListCategories(ctx context.Context, systemID string) ([]models.Category, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT id, system_id, parent_id, name FROM category WHERE system_id = ? AND parent_id IS NULL ORDER BY name`,
		systemID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanCategories(rows)
}

// ListSubcategories returns immediate children of a category.
func (q *CategoryQueries) ListSubcategories(ctx context.Context, parentID string) ([]models.Category, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT id, system_id, parent_id, name FROM category WHERE parent_id = ? ORDER BY name`,
		parentID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanCategories(rows)
}

// ListAllCategoriesFlat fetches all categories for a system and returns them flat with depth (BFS order).
func (q *CategoryQueries) ListAllCategoriesFlat(ctx context.Context, systemID string) ([]models.FlatCategory, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT id, system_id, parent_id, name FROM category WHERE system_id = ? ORDER BY name`,
		systemID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	all, err := scanCategories(rows)
	if err != nil {
		return nil, err
	}

	childrenOf := make(map[string][]models.Category, len(all))
	for _, c := range all {
		if c.ParentID != nil {
			childrenOf[*c.ParentID] = append(childrenOf[*c.ParentID], c)
		}
	}

	type qitem struct {
		cat   models.Category
		depth int
	}
	var result []models.FlatCategory
	queue := make([]qitem, 0, len(all))
	for _, c := range all {
		if c.ParentID == nil {
			queue = append(queue, qitem{c, 0})
		}
	}
	for len(queue) > 0 {
		item := queue[0]
		queue = queue[1:]
		result = append(result, models.FlatCategory{
			ID:       item.cat.ID,
			SystemID: item.cat.SystemID,
			ParentID: item.cat.ParentID,
			Name:     item.cat.Name,
			Depth:    item.depth,
		})
		for _, child := range childrenOf[item.cat.ID] {
			queue = append(queue, qitem{child, item.depth + 1})
		}
	}
	return result, nil
}

// AddCategory creates a new category node.
func (q *CategoryQueries) AddCategory(ctx context.Context, systemID string, parentID *string, name string) (*models.Category, error) {
	id := security.RandomString()
	_, err := q.DB.ExecContext(ctx,
		`INSERT INTO category (id, system_id, parent_id, name) VALUES (?, ?, ?, ?)`,
		id, systemID, parentID, name,
	)
	if err != nil {
		return nil, err
	}
	return &models.Category{ID: id, SystemID: systemID, ParentID: parentID, Name: name}, nil
}

// DeleteCategory removes a category and cascades to its children.
func (q *CategoryQueries) DeleteCategory(ctx context.Context, id string) error {
	_, err := q.DB.ExecContext(ctx, `DELETE FROM category WHERE id = ?`, id)
	return err
}

func scanCategories(rows *sql.Rows) ([]models.Category, error) {
	var cats []models.Category
	for rows.Next() {
		var c models.Category
		var parentID sql.NullString
		if err := rows.Scan(&c.ID, &c.SystemID, &parentID, &c.Name); err != nil {
			return nil, err
		}
		if parentID.Valid {
			c.ParentID = &parentID.String
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func categoryAncestorPath(ctx context.Context, db *database.Conn, id string) (string, error) {
	if id == "" {
		return "", nil
	}
	var path []string
	cur := id
	for cur != "" {
		var parent sql.NullString
		err := db.QueryRowContext(ctx, `SELECT parent_id FROM category WHERE id = ?`, cur).Scan(&parent)
		if err == sql.ErrNoRows {
			break
		}
		if err != nil {
			return "", err
		}
		path = append(path, cur)
		if parent.Valid {
			cur = parent.String
		} else {
			cur = ""
		}
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return strings.Join(path, " > "), nil
}

func categoryAncestorNamePath(ctx context.Context, db *database.Conn, id string) (string, error) {
	if id == "" {
		return "", nil
	}
	var path []string
	cur := id
	for cur != "" {
		var name string
		var parent sql.NullString
		err := db.QueryRowContext(ctx, `SELECT name, parent_id FROM category WHERE id = ?`, cur).Scan(&name, &parent)
		if err == sql.ErrNoRows {
			break
		}
		if err != nil {
			return "", err
		}
		path = append(path, name)
		if parent.Valid {
			cur = parent.String
		} else {
			cur = ""
		}
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return strings.Join(path, " > "), nil
}

// listCategoryTree fetches all categories for a system and returns them as a root-level slice with nested children.
func listCategoryTree(ctx context.Context, db *database.Conn, systemID string) ([]models.Category, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, system_id, parent_id, name FROM category WHERE system_id = ? ORDER BY name`,
		systemID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	all, err := scanCategories(rows)
	if err != nil {
		return nil, err
	}

	childrenOf := make(map[string][]models.Category, len(all))
	for _, c := range all {
		if c.ParentID != nil {
			childrenOf[*c.ParentID] = append(childrenOf[*c.ParentID], c)
		}
	}

	var attachChildren func(c *models.Category)
	attachChildren = func(c *models.Category) {
		c.Children = childrenOf[c.ID]
		for i := range c.Children {
			attachChildren(&c.Children[i])
		}
	}

	var roots []models.Category
	for _, c := range all {
		if c.ParentID == nil {
			roots = append(roots, c)
		}
	}
	for i := range roots {
		attachChildren(&roots[i])
	}
	return roots, nil
}

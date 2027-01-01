package handlers

import (
	"github.com/gofiber/fiber/v3"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

func parseStringID(c fiber.Ctx, name string) (string, error) {
	v := c.Params(name)
	if v == "" {
		return "", fiber.ErrBadRequest
	}
	return v, nil
}

// CategorySystems returns all category systems.
func CategorySystems(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	systems, err := db.ListCategorySystems(c.Context())
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Category systems", map[string]any{
		"systems": systems,
		"total":   len(systems),
	})
}

// AddCategorySystem creates a new category system.
func AddCategorySystem(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	body := new(models.CategorySystem)
	if err := c.Bind().JSON(body); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}
	if err := body.Validate(); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}

	system, err := db.AddCategorySystem(c.Context(), body.Name)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Category system added", system)
}

// DeleteCategorySystem deletes a category system (cascades to categories).
func DeleteCategorySystem(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	id, err := parseStringID(c, "system_id")
	if err != nil {
		return webutil.StatusBadRequest(c, "invalid system_id")
	}

	ok, err := db.DeleteCategorySystem(c.Context(), id)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	if !ok {
		return webutil.StatusBadRequest(c, "system not found or protected")
	}

	return webutil.StatusOK(c, "Category system deleted", nil)
}

// ListCategories returns root categories for a system.
func ListCategories(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	id, err := parseStringID(c, "system_id")
	if err != nil {
		return webutil.StatusBadRequest(c, "invalid system_id")
	}

	cats, err := db.ListCategories(c.Context(), id)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Categories", map[string]any{
		"categories": cats,
		"total":      len(cats),
	})
}

// ListAllCategoriesFlat returns all categories for a system as a flat list with depth info.
func ListAllCategoriesFlat(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	id, err := parseStringID(c, "system_id")
	if err != nil {
		return webutil.StatusBadRequest(c, "invalid system_id")
	}

	cats, err := db.ListAllCategoriesFlat(c.Context(), id)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "FlatCategories", map[string]any{
		"categories": cats,
		"total":      len(cats),
	})
}

// AddCategory creates a category (root or subcategory).
func AddCategory(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	systemID, err := parseStringID(c, "system_id")
	if err != nil {
		return webutil.StatusBadRequest(c, "invalid system_id")
	}

	body := new(models.Category)
	if err := c.Bind().JSON(body); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}
	body.SystemID = systemID
	if err := body.Validate(); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}

	cat, err := db.AddCategory(c.Context(), systemID, body.ParentID, body.Name)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Category added", cat)
}

// ListSubcategories returns immediate children of a category.
func ListSubcategories(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	id, err := parseStringID(c, "category_id")
	if err != nil {
		return webutil.StatusBadRequest(c, "invalid category_id")
	}

	cats, err := db.ListSubcategories(c.Context(), id)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Subcategories", map[string]any{
		"categories": cats,
		"total":      len(cats),
	})
}

// HiddenCategories returns all category IDs hidden from the public site.
func HiddenCategories(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	ids, err := db.GetHiddenCategories(c.Context())
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	if ids == nil {
		ids = []string{}
	}
	return webutil.StatusOK(c, "Hidden categories", map[string]any{"hidden": ids})
}

// SetHiddenCategory adds or removes a category from the hidden list.
func SetHiddenCategory(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	var body struct {
		CategoryID string `json:"category_id"`
		Hidden     bool   `json:"hidden"`
	}
	if err := c.Bind().JSON(&body); err != nil || body.CategoryID == "" {
		return webutil.StatusBadRequest(c, "category_id required")
	}

	if err := db.SetCategoryHidden(c.Context(), body.CategoryID, body.Hidden); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	return webutil.StatusOK(c, "Updated", nil)
}

// DeleteCategory deletes a category and its descendants.
func DeleteCategory(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	id, err := parseStringID(c, "category_id")
	if err != nil {
		return webutil.StatusBadRequest(c, "invalid category_id")
	}

	if err := db.DeleteCategory(c.Context(), id); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Category deleted", nil)
}

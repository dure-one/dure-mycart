package handlers

import (
	"github.com/gofiber/fiber/v3"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/errors"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

// ProductSlots returns all slots for a product, identified by slug.
//
// @Summary      List product slots (public)
// @Tags         Products
// @Produce      json
// @Param        product_slug path string true "Product slug"
// @Success      200 {object} webutil.HTTPResponse{result=models.ProductSlots}
// @Router       /api/products/{product_slug}/slots [get]
func ProductSlots(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	slug := c.Params("product_slug")

	product, err := db.Product(c.Context(), false, slug)
	if err != nil {
		if errors.Is(err, errors.ErrProductNotFound) {
			return webutil.StatusNotFound(c)
		}
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	slots, err := db.ListSlots(c.Context(), product.ID)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.Response(c, fiber.StatusOK, "Slots", models.ProductSlots{
		Slots: slots,
		Total: len(slots),
	})
}

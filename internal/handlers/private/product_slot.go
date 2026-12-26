package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/errors"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

// ListProductSlots returns all slots for a product.
//
// @Summary      List product slots
// @Tags         Products
// @Security     BearerAuth
// @Produce      json
// @Param        product_id path string true "Product ID"
// @Success      200 {object} webutil.HTTPResponse{result=models.ProductSlots}
// @Router       /api/_/products/{product_id}/slots [get]
func ListProductSlots(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	productID := c.Params("product_id")

	slots, err := db.ListSlots(c.Context(), productID)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.Response(c, fiber.StatusOK, "Slots", models.ProductSlots{
		Slots: slots,
		Total: len(slots),
	})
}

// AddProductSlot creates a new slot for a product.
//
// @Summary      Add product slot
// @Tags         Products
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        product_id path  string            true "Product ID"
// @Param        body       body  models.ProductSlot true "Slot"
// @Success      200 {object} webutil.HTTPResponse{result=models.ProductSlot}
// @Router       /api/_/products/{product_id}/slots [post]
func AddProductSlot(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	productID := c.Params("product_id")

	slot := new(models.ProductSlot)
	if err := c.Bind().Body(slot); err != nil {
		return webutil.StatusBadRequest(c, err.Error())
	}

	if slot.StartTime == "" || slot.EndTime == "" {
		return webutil.StatusBadRequest(c, "start_time and end_time are required")
	}
	const tFmt = "2006-01-02T15:04"
	tStart, errS := time.Parse(tFmt, slot.StartTime)
	tEnd, errE := time.Parse(tFmt, slot.EndTime)
	if errS != nil || errE != nil || !tStart.Before(tEnd) {
		return webutil.StatusBadRequest(c, "start_time must be before end_time")
	}
	if slot.Capacity < 1 {
		slot.Capacity = 1
	}
	if slot.Capacity > 10000 {
		return webutil.StatusBadRequest(c, "capacity out of range")
	}
	slot.ProductID = productID

	overlap, err := db.SlotOverlapExists(c.Context(), productID, slot.StartTime, slot.EndTime)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}
	if overlap {
		return webutil.StatusBadRequest(c, "slot overlaps with an existing slot")
	}

	created, err := db.AddSlot(c.Context(), slot)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.Response(c, fiber.StatusOK, "Slot added", created)
}

// DeleteProductSlot removes a slot from a product.
//
// @Summary      Delete product slot
// @Tags         Products
// @Security     BearerAuth
// @Produce      json
// @Param        product_id path string true "Product ID"
// @Param        slot_id    path string true "Slot ID"
// @Success      200 {object} webutil.HTTPResponse
// @Router       /api/_/products/{product_id}/slots/{slot_id} [delete]
func DeleteProductSlot(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	productID := c.Params("product_id")
	slotID := c.Params("slot_id")

	err := db.DeleteSlot(c.Context(), productID, slotID)
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return webutil.StatusNotFound(c)
		}
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.Response(c, fiber.StatusOK, "Slot deleted", nil)
}

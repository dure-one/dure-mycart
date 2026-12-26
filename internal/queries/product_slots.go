//go:build !sqlc

package queries

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/pkg/errors"
	"github.com/dure-one/dure-mycart/pkg/security"
)

// ListSlots returns all slots for a product, ordered by start_time ascending.
func (q *ProductQueries) ListSlots(ctx context.Context, productID string) ([]models.ProductSlot, error) {
	query := fmt.Sprintf(`
		SELECT id, product_id, start_time, end_time, capacity, %s
		FROM product_slot
		WHERE product_id = ?
		ORDER BY start_time ASC
	`, q.DB.Dialect().Epoch("created"))

	rows, err := q.DB.QueryContext(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("list slots: %w", err)
	}
	defer rows.Close()

	var slots []models.ProductSlot
	for rows.Next() {
		var s models.ProductSlot
		var startTime, endTime sql.NullString
		var created sql.NullInt64
		if err := rows.Scan(&s.ID, &s.ProductID, &startTime, &endTime, &s.Capacity, &created); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}
		s.StartTime = startTime.String
		s.EndTime = endTime.String
		s.Created = created.Int64
		slots = append(slots, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list slots rows: %w", err)
	}
	if slots == nil {
		slots = []models.ProductSlot{}
	}
	return slots, nil
}

// AddSlot inserts a new slot and returns it with generated ID and created timestamp.
func (q *ProductQueries) AddSlot(ctx context.Context, slot *models.ProductSlot) (*models.ProductSlot, error) {
	slot.ID = security.RandomString()

	query := fmt.Sprintf(`
		INSERT INTO product_slot (id, product_id, start_time, end_time, capacity)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, product_id, start_time, end_time, capacity, %s
	`, q.DB.Dialect().Epoch("created"))

	var startTime, endTime sql.NullString
	var created sql.NullInt64
	err := q.DB.QueryRowContext(ctx, query,
		slot.ID, slot.ProductID, slot.StartTime, slot.EndTime, slot.Capacity,
	).Scan(&slot.ID, &slot.ProductID, &startTime, &endTime, &slot.Capacity, &created)
	if err != nil {
		return nil, fmt.Errorf("add slot: %w", err)
	}
	slot.StartTime = startTime.String
	slot.EndTime = endTime.String
	slot.Created = created.Int64
	return slot, nil
}

// DeleteSlot removes a slot by id, scoped to productID.
func (q *ProductQueries) DeleteSlot(ctx context.Context, productID, slotID string) error {
	result, err := q.DB.ExecContext(ctx,
		`DELETE FROM product_slot WHERE id = ? AND product_id = ?`,
		slotID, productID,
	)
	if err != nil {
		return fmt.Errorf("delete slot: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete slot rows affected: %w", err)
	}
	if n == 0 {
		return errors.ErrNotFound
	}
	return nil
}

// SlotExists returns true if a slot with given slotID belongs to productID.
func (q *ProductQueries) SlotExists(ctx context.Context, productID, slotID string) (bool, error) {
	if slotID == "" {
		return false, nil
	}
	var count int
	err := q.DB.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM product_slot WHERE id = ? AND product_id = ?`,
		slotID, productID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("slot exists: %w", err)
	}
	return count > 0, nil
}

// SlotOverlapExists returns true if any existing slot for the product overlaps the given time window.
// Overlap condition: existing.start_time < newEnd AND existing.end_time > newStart.
// ISO 8601 strings ("2027-11-15T09:30") sort correctly as strings, so string comparison is valid.
func (q *ProductQueries) SlotOverlapExists(ctx context.Context, productID, startTime, endTime string) (bool, error) {
	var count int
	err := q.DB.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM product_slot WHERE product_id = ? AND start_time < ? AND end_time > ?`,
		productID, endTime, startTime,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("slot overlap check: %w", err)
	}
	return count > 0, nil
}

// SlotByID returns a slot by its ID scoped to productID.
func (q *ProductQueries) SlotByID(ctx context.Context, productID, slotID string) (*models.ProductSlot, error) {
	query := fmt.Sprintf(`
		SELECT id, product_id, start_time, end_time, capacity, %s
		FROM product_slot WHERE id = ? AND product_id = ?
	`, q.DB.Dialect().Epoch("created"))
	var s models.ProductSlot
	var startTime, endTime sql.NullString
	var created sql.NullInt64
	err := q.DB.QueryRowContext(ctx, query, slotID, productID).
		Scan(&s.ID, &s.ProductID, &startTime, &endTime, &s.Capacity, &created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.ErrNotFound
		}
		return nil, fmt.Errorf("slot by id: %w", err)
	}
	s.StartTime = startTime.String
	s.EndTime = endTime.String
	s.Created = created.Int64
	return &s, nil
}

// SlotBookingCount returns the number of active carts (not canceled/failed) that have
// booked the given slot_id for the given product.
func (q *ProductQueries) SlotBookingCount(ctx context.Context, productID, slotID string) (int, error) {
	d := q.DB.Dialect()
	query := fmt.Sprintf(`
		SELECT COUNT(DISTINCT c.id)
		FROM cart AS c, %s AS item
		WHERE %s = ?
		  AND %s = ?
		  AND c.payment_status NOT IN ('canceled', 'failed')
	`,
		d.JSONArrayElements("c.cart"),
		d.JSONItemAttr("item", "id"),
		d.JSONItemAttr("item", "schedule_data.slot_id"),
	)
	var count int
	err := q.DB.QueryRowContext(ctx, query, productID, slotID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("slot booking count: %w", err)
	}
	return count, nil
}

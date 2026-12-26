package queries

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/pkg/security"
)

func TestListSlots_Empty(t *testing.T) {
	db, ctx := bootstrap(t)

	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	slots, err := db.ListSlots(ctx, p.ID)
	require.NoError(t, err)
	assert.NotNil(t, slots)
	assert.Len(t, slots, 0)
}

func TestAddSlot(t *testing.T) {
	db, ctx := bootstrap(t)

	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	slot := &models.ProductSlot{
		ProductID: p.ID,
		StartTime: "2027-06-01T10:00:00",
		EndTime:   "2027-06-01T12:00:00",
		Capacity:  5,
	}
	created, err := db.AddSlot(ctx, slot)
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, p.ID, created.ProductID)
	assert.Equal(t, 5, created.Capacity)
	assert.NotZero(t, created.Created)
}

func TestListSlots_OrderedByStartTime(t *testing.T) {
	db, ctx := bootstrap(t)

	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	_, err = db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID,
		StartTime: "2027-07-02T10:00:00",
		EndTime:   "2027-07-02T11:00:00",
		Capacity:  1,
	})
	require.NoError(t, err)

	_, err = db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID,
		StartTime: "2027-07-01T10:00:00",
		EndTime:   "2027-07-01T11:00:00",
		Capacity:  2,
	})
	require.NoError(t, err)

	slots, err := db.ListSlots(ctx, p.ID)
	require.NoError(t, err)
	require.Len(t, slots, 2)
	assert.Less(t, slots[0].StartTime, slots[1].StartTime)
}

func TestDeleteSlot(t *testing.T) {
	db, ctx := bootstrap(t)

	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	created, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID,
		StartTime: "2027-08-01T10:00:00",
		EndTime:   "2027-08-01T12:00:00",
		Capacity:  3,
	})
	require.NoError(t, err)

	err = db.DeleteSlot(ctx, p.ID, created.ID)
	require.NoError(t, err)

	slots, err := db.ListSlots(ctx, p.ID)
	require.NoError(t, err)
	assert.Len(t, slots, 0)
}

func TestDeleteSlot_WrongProduct(t *testing.T) {
	db, ctx := bootstrap(t)

	p1, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	p2Input := validProductInput()
	p2Input.Slug = "t-shirt-2"
	p2, err := db.AddProduct(ctx, p2Input)
	require.NoError(t, err)

	created, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p1.ID,
		StartTime: "2027-09-01T10:00:00",
		EndTime:   "2027-09-01T12:00:00",
		Capacity:  1,
	})
	require.NoError(t, err)

	// Attempt to delete with wrong product_id — must fail
	err = db.DeleteSlot(ctx, p2.ID, created.ID)
	assert.Error(t, err)
}

// TestAddSlot_CapacityStored verifies capacity is stored and returned unchanged.
func TestAddSlot_CapacityStored(t *testing.T) {
	db, ctx := bootstrap(t)

	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	created, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID,
		StartTime: "2027-11-01T10:00",
		EndTime:   "2027-11-01T12:00",
		Capacity:  42,
	})
	require.NoError(t, err)
	assert.Equal(t, 42, created.Capacity)
}

// TestAddSlot_TimeFormatPreserved verifies that start_time and end_time strings
// are stored and retrieved verbatim. With a TIMESTAMP column type PostgreSQL
// would reformat via time.Time → RFC3339, breaking this assertion.
func TestAddSlot_TimeFormatPreserved(t *testing.T) {
	db, ctx := bootstrap(t)

	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	const start = "2027-11-15T09:30"
	const end = "2027-11-15T11:00"

	created, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID,
		StartTime: start,
		EndTime:   end,
		Capacity:  1,
	})
	require.NoError(t, err)
	assert.Equal(t, start, created.StartTime, "start_time must round-trip verbatim")
	assert.Equal(t, end, created.EndTime, "end_time must round-trip verbatim")

	slots, err := db.ListSlots(ctx, p.ID)
	require.NoError(t, err)
	require.Len(t, slots, 1)
	assert.Equal(t, start, slots[0].StartTime, "start_time must round-trip verbatim via ListSlots")
	assert.Equal(t, end, slots[0].EndTime, "end_time must round-trip verbatim via ListSlots")
}

func TestSlotExists(t *testing.T) {
	db, ctx := bootstrap(t)

	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)

	created, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID,
		StartTime: "2027-10-01T10:00:00",
		EndTime:   "2027-10-01T12:00:00",
		Capacity:  2,
	})
	require.NoError(t, err)

	exists, err := db.SlotExists(ctx, p.ID, created.ID)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = db.SlotExists(ctx, p.ID, "nonexistent_id_x")
	require.NoError(t, err)
	assert.False(t, exists)

	// Empty string
	exists, err = db.SlotExists(ctx, p.ID, "")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestSlotOverlapExists_NoOverlap(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	_, err = db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-01-01T10:00", EndTime: "2028-01-01T12:00", Capacity: 1,
	})
	require.NoError(t, err)

	// Different day — no overlap
	ov, err := db.SlotOverlapExists(ctx, p.ID, "2028-01-02T10:00", "2028-01-02T12:00")
	require.NoError(t, err)
	assert.False(t, ov)
}

func TestSlotOverlapExists_ExactDuplicate(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	_, err = db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-02-01T10:00", EndTime: "2028-02-01T12:00", Capacity: 1,
	})
	require.NoError(t, err)

	ov, err := db.SlotOverlapExists(ctx, p.ID, "2028-02-01T10:00", "2028-02-01T12:00")
	require.NoError(t, err)
	assert.True(t, ov)
}

func TestSlotOverlapExists_PartialOverlap(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	_, err = db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-03-01T10:00", EndTime: "2028-03-01T12:00", Capacity: 1,
	})
	require.NoError(t, err)

	// B starts inside A's window
	ov, err := db.SlotOverlapExists(ctx, p.ID, "2028-03-01T11:00", "2028-03-01T13:00")
	require.NoError(t, err)
	assert.True(t, ov)
}

func TestSlotOverlapExists_Adjacent(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	_, err = db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-04-01T10:00", EndTime: "2028-04-01T12:00", Capacity: 1,
	})
	require.NoError(t, err)

	// B starts exactly when A ends — adjacent, NOT an overlap (strict >)
	ov, err := db.SlotOverlapExists(ctx, p.ID, "2028-04-01T12:00", "2028-04-01T14:00")
	require.NoError(t, err)
	assert.False(t, ov)
}

func TestSlotOverlapExists_DifferentProduct(t *testing.T) {
	db, ctx := bootstrap(t)
	p1, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	inp2 := validProductInput()
	inp2.Slug = "product-b"
	p2, err := db.AddProduct(ctx, inp2)
	require.NoError(t, err)

	_, err = db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p1.ID, StartTime: "2028-05-01T10:00", EndTime: "2028-05-01T12:00", Capacity: 1,
	})
	require.NoError(t, err)

	// Same time window but different product — not an overlap
	ov, err := db.SlotOverlapExists(ctx, p2.ID, "2028-05-01T10:00", "2028-05-01T12:00")
	require.NoError(t, err)
	assert.False(t, ov)
}

func TestSlotByID(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	created, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-06-01T09:00", EndTime: "2028-06-01T11:00", Capacity: 7,
	})
	require.NoError(t, err)

	got, err := db.SlotByID(ctx, p.ID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, "2028-06-01T09:00", got.StartTime)
	assert.Equal(t, "2028-06-01T11:00", got.EndTime)
	assert.Equal(t, 7, got.Capacity)
}

func TestSlotBookingCount_Zero(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	slot, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-07-01T10:00", EndTime: "2028-07-01T12:00", Capacity: 3,
	})
	require.NoError(t, err)

	count, err := db.SlotBookingCount(ctx, p.ID, slot.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestSlotBookingCount_Active(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	slot, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-08-01T10:00", EndTime: "2028-08-01T12:00", Capacity: 3,
	})
	require.NoError(t, err)

	// Insert a cart row with this slot_id as an active booking
	cartID := security.RandomString()
	cartJSON := fmt.Sprintf(`[{"id":%q,"schedule_data":{"slot_id":%q}}]`, p.ID, slot.ID)
	_, err = db.ProductQueries.DB.ExecContext(ctx,
		`INSERT INTO cart (id, email, cart, amount_total, currency, payment_id, payment_status, payment_system)
		 VALUES (?, ?, ?, 0, 'KRW', '', 'new', 'dummy')`,
		cartID, "test@example.com", cartJSON,
	)
	require.NoError(t, err)

	count, err := db.SlotBookingCount(ctx, p.ID, slot.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestSlotBookingCount_CanceledNotCounted(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	slot, err := db.AddSlot(ctx, &models.ProductSlot{
		ProductID: p.ID, StartTime: "2028-09-01T10:00", EndTime: "2028-09-01T12:00", Capacity: 3,
	})
	require.NoError(t, err)

	cartID := security.RandomString()
	cartJSON := fmt.Sprintf(`[{"id":%q,"schedule_data":{"slot_id":%q}}]`, p.ID, slot.ID)
	_, err = db.ProductQueries.DB.ExecContext(ctx,
		`INSERT INTO cart (id, email, cart, amount_total, currency, payment_id, payment_status, payment_system)
		 VALUES (?, ?, ?, 0, 'KRW', '', 'canceled', 'dummy')`,
		cartID, "test@example.com", cartJSON,
	)
	require.NoError(t, err)

	count, err := db.SlotBookingCount(ctx, p.ID, slot.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "canceled cart must not count toward capacity")
}

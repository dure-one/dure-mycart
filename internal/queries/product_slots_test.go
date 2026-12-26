package queries

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dure-one/dure-mycart/internal/models"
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

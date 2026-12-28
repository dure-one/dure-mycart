package queries

import (
	"fmt"
	"testing"
	"time"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/pkg/litepay"
)

func TestCartsForSchedule_RespectsLimit(t *testing.T) {
	db, ctx := bootstrap(t)

	rangeStart := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rangeEnd := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	eventTime := "2026-01-15T10:00:00Z"

	for i := range 3 {
		if err := db.AddCart(ctx, &models.Cart{
			Core:          models.Core{ID: fmt.Sprintf("sched-cart-%d", i)},
			Email:         fmt.Sprintf("buyer%d@example.com", i),
			PaymentStatus: litepay.UNPAID,
			Cart: []models.CartProduct{
				{
					ProductID: fmt.Sprintf("prod-%d", i),
					Quantity:  1,
					ScheduleData: map[string]any{
						"start_time": eventTime,
					},
				},
			},
		}); err != nil {
			t.Fatalf("AddCart %d: %v", i, err)
		}
	}

	// limit=2: must return at most 2, even though 3 qualify.
	events, err := db.CartsForSchedule(ctx, rangeStart, rangeEnd, 2)
	if err != nil {
		t.Fatalf("CartsForSchedule: %v", err)
	}
	if len(events) > 2 {
		t.Errorf("expected at most 2 events, got %d (LIMIT not enforced)", len(events))
	}
	if len(events) == 0 {
		t.Error("expected at least 1 event")
	}
}

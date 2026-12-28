package queries

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/dure-one/dure-mycart/internal/models"
)

// ScheduleEvent is a flattened cart record for the calendar view.
type ScheduleEvent struct {
	CartID        string   `json:"cart_id"`
	Email         string   `json:"email"`
	AmountTotal   int      `json:"amount_total"`
	Currency      string   `json:"currency"`
	PaymentStatus string   `json:"payment_status"`
	EventTime     string   `json:"event_time"`
	EventEnd      *string  `json:"event_end,omitempty"`
	ProductID     string   `json:"product_id"`
	ProductNames  []string `json:"product_names"`
}

var knownDatetimeKeys = []string{"start_time", "depart_time", "completion_date"}

func extractScheduleTime(data map[string]any) (start string, end *string) {
	for _, key := range knownDatetimeKeys {
		if v, ok := data[key].(string); ok && v != "" {
			start = v
			break
		}
	}
	if et, ok := data["end_time"].(string); ok && et != "" {
		end = &et
	}
	return
}

// CartsForSchedule returns carts whose primary schedule datetime falls in [rangeStart, rangeEnd).
// limit caps the SQL scan; pass 1000 in production.
// shortcut: in-memory date filter; add schedule_start column for SQL-level filtering when needed.
func (q *CartQueries) CartsForSchedule(ctx context.Context, rangeStart, rangeEnd time.Time, limit int) ([]*ScheduleEvent, error) {
	const qry = `SELECT id, email, amount_total, currency, payment_status, cart FROM cart ORDER BY created DESC LIMIT ?`
	rows, err := q.DB.QueryContext(ctx, qry, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var events []*ScheduleEvent
	for rows.Next() {
		var email, cartJSON sql.NullString
		cart := &models.Cart{}
		if err := rows.Scan(&cart.ID, &email, &cart.AmountTotal, &cart.Currency, &cart.PaymentStatus, &cartJSON); err != nil {
			return nil, err
		}
		cart.Email = email.String

		if cartJSON.Valid && cartJSON.String != "" {
			if err := json.Unmarshal([]byte(cartJSON.String), &cart.Cart); err != nil {
				continue
			}
		}

		var eventTime string
		var eventEnd *string
		var firstProductID string
		names := []string{}

		for _, item := range cart.Cart {
			if item.ScheduleData == nil {
				continue
			}
			s, e := extractScheduleTime(item.ScheduleData)
			if s != "" && eventTime == "" {
				eventTime = s
				eventEnd = e
			}
			if firstProductID == "" {
				firstProductID = item.ProductID
			}
			if pn, ok := item.ScheduleData["product_name"].(string); ok && pn != "" {
				names = append(names, pn)
			}
		}

		if eventTime == "" {
			continue
		}

		t, terr := time.Parse(time.RFC3339, eventTime)
		if terr != nil {
			t, terr = time.Parse("2006-01-02T15:04", eventTime)
			if terr != nil {
				continue
			}
		}
		if t.Before(rangeStart) || !t.Before(rangeEnd) {
			continue
		}

		events = append(events, &ScheduleEvent{
			CartID:        cart.ID,
			Email:         cart.Email,
			AmountTotal:   cart.AmountTotal,
			Currency:      cart.Currency,
			PaymentStatus: string(cart.PaymentStatus),
			EventTime:     eventTime,
			EventEnd:      eventEnd,
			ProductID:     firstProductID,
			ProductNames:  names,
		})
	}
	return events, rows.Err()
}

package models

import validation "github.com/go-ozzo/ozzo-validation/v4"

// KRP schedule type constants.
const (
	KRPCourier    = "KRP_COURIER"
	KRPDevelop    = "KRP_DEVELOP"
	KRPFood       = "KRP_FOOD"
	KRPFreight    = "KRP_FREIGHT"
	KRPLodging    = "KRP_LODGING"
	KRPMoving     = "KRP_MOVING"
	KRPPublishing = "KRP_PUBLISHING"
	KRPTaxi       = "KRP_TAXI"
)

// ScheduleFieldDef defines one field the customer must/may supply at checkout.
type ScheduleFieldDef struct {
	Key              string `json:"key"`
	Label            string `json:"label"`
	Type             string `json:"type"`              // "text" | "datetime" | "duration" | "number"
	Required         bool   `json:"required"`
	HideFromCustomer bool   `json:"hide_from_customer,omitempty"` // true = admin-only setup field
	Role             string `json:"role,omitempty"`               // "" | "product" | "smallorder" | "address" | "category" (category = legacy alias for smallorder)
	DefaultValue     string `json:"default_value,omitempty"`
	SourceCategoryID string `json:"source_category_id,omitempty"` // for role=smallorder: category to fetch products from
	Formula          string `json:"formula,omitempty"`            // for type=formula: arithmetic expression using field keys and "price"
}

// ScheduleConfig holds the schedule settings for a schedulable product.
type ScheduleConfig struct {
	KRPType  string             `json:"krp_type"`
	Mode     string             `json:"mode"`     // "slot" | "product"
	Required bool               `json:"required"` // whether schedule_data is mandatory at checkout
	Fields   []ScheduleFieldDef `json:"fields"`
}

// Validate validates ScheduleConfig.
func (v ScheduleConfig) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.KRPType, validation.Required,
			validation.In(KRPCourier, KRPDevelop, KRPFood, KRPFreight,
				KRPLodging, KRPMoving, KRPPublishing, KRPTaxi)),
		validation.Field(&v.Mode, validation.Required, validation.In("slot", "product")),
		validation.Field(&v.Fields, validation.Length(0, 20)),
	)
}

// DefaultScheduleFields is the conventional field set per KRP type.
// Admin can override after creation. HideFromCustomer=true fields are setup-only.
var DefaultScheduleFields = map[string][]ScheduleFieldDef{
	KRPCourier: {
		{Key: "transport_type", Label: "배송종류/운송차종류", Type: "text", Required: true, Role: "product"},
		{Key: "origin", Label: "출발지", Type: "text", Required: true, Role: "address"},
		{Key: "destination", Label: "도착지", Type: "text", Required: true, Role: "address"},
		{Key: "prep_time", Label: "준비시간", Type: "duration", HideFromCustomer: true},
		{Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true},
		{Key: "duration", Label: "소요시간", Type: "duration", Required: true},
	},
	KRPDevelop: {
		{Key: "dev_type", Label: "개발종류", Type: "text", Required: true, Role: "product"},
		{Key: "completion_date", Label: "개발완료날짜", Type: "datetime", Required: true},
		{Key: "budget", Label: "예산", Type: "number", Required: true},
	},
	KRPFood: {
		{Key: "seat", Label: "현장예약자리", Type: "text", Required: true, Role: "product"},
		{Key: "food", Label: "음식", Type: "text", Required: true, Role: "smallorder"},
		{Key: "prep_time", Label: "준비시간", Type: "duration", HideFromCustomer: true},
		{Key: "start_time", Label: "시작시간", Type: "datetime", Required: true},
	},
	KRPFreight: {
		{Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: true, Role: "product"},
		{Key: "cargo_type", Label: "화물종류", Type: "text", Required: true, Role: "smallorder"},
		{Key: "origin", Label: "출발지", Type: "text", Required: true, Role: "address"},
		{Key: "destination", Label: "도착지", Type: "text", Required: true, Role: "address"},
		{Key: "prep_time", Label: "준비시간", Type: "duration", HideFromCustomer: true},
		{Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true},
		{Key: "duration", Label: "소요시간", Type: "duration", Required: true},
	},
	KRPLodging: {
		{Key: "room_type", Label: "방종류", Type: "text", Required: true, Role: "product"},
		{Key: "room_number", Label: "방번호", Type: "text", Required: true, Role: "smallorder"},
		{Key: "prep_time", Label: "준비시간", Type: "duration", HideFromCustomer: true},
		{Key: "start_time", Label: "시작시간", Type: "datetime", Required: true},
		{Key: "end_time", Label: "종료시간", Type: "datetime", Required: true},
	},
	KRPMoving: {
		{Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: true, Role: "product"},
		{Key: "move_type", Label: "이사종류", Type: "text", Required: true, Role: "smallorder"},
		{Key: "origin", Label: "출발지", Type: "text", Required: true, Role: "address"},
		{Key: "destination", Label: "도착지", Type: "text", Required: true, Role: "address"},
		{Key: "start_time", Label: "시작시간", Type: "datetime", Required: true},
	},
	KRPPublishing: {},
	KRPTaxi: {
		{Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: true, Role: "product"},
		{Key: "origin", Label: "출발지", Type: "text", Required: true, Role: "address"},
		{Key: "destination", Label: "도착지", Type: "text", Required: true, Role: "address"},
		{Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true},
		{Key: "duration", Label: "소요시간", Type: "duration", Required: true},
	},
}

// ProductSlot is a bookable time window for a schedulable product.
type ProductSlot struct {
	ID        string `json:"id"`
	ProductID string `json:"product_id"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Capacity  int    `json:"capacity"`
	Created   int64  `json:"created"`
}

// ProductSlots wraps a slice of ProductSlot for API responses.
type ProductSlots struct {
	Slots []ProductSlot `json:"slots"`
	Total int           `json:"total"`
}

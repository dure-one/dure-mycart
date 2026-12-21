package queries

import (
	"strconv"

	"github.com/dure-one/dure-mycart/internal/models"
)

// sellerinfoSeedMap converts a Sellerinfo into the DB key/value pairs seeded at install time.
// Only non-empty string fields are included; enabled is always written.
func sellerinfoSeedMap(s *models.Sellerinfo) map[string]string {
	m := map[string]string{
		"dureone_enabled": strconv.FormatBool(s.Enabled),
	}
	if s.BusinessName != "" {
		m["dureone_business_name"] = s.BusinessName
	}
	if s.Representative != "" {
		m["dureone_representative"] = s.Representative
	}
	if s.CustomerService != "" {
		m["dureone_customer_service"] = s.CustomerService
	}
	if s.BusinessRegNumber != "" {
		m["dureone_business_reg_number"] = s.BusinessRegNumber
	}
	if s.BusinessAddress != "" {
		m["dureone_business_address"] = s.BusinessAddress
	}
	if s.EcommerceLicense != "" {
		m["dureone_ecommerce_license"] = s.EcommerceLicense
	}
	if s.Email != "" {
		m["dureone_email"] = s.Email
	}
	return m
}

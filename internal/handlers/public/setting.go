package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	showprovider "github.com/nikescar/showprovider-fiber"

	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/internal/queries"
	"github.com/dure-one/dure-mycart/pkg/logging"
	"github.com/dure-one/dure-mycart/pkg/webutil"
)

// Ping returns a pong response for health checks.
//
// @Summary      Health check
// @Description  Returns pong for liveness probes
// @Tags         Public
// @Produce      json
// @Success      200 {object} webutil.HTTPResponse "Pong"
// @Router       /ping [get]
func Ping(c fiber.Ctx) error {
	return webutil.Response(c, fiber.StatusOK, "Pong", nil)
}

// Settings returns public settings including main, social, payment, and pages.
//
// @Summary      Get public settings
// @Description  Get site name, domain, currency, social links, and published pages
// @Tags         Public
// @Produce      json
// @Success      200 {object} webutil.HTTPResponse "Public settings"
// @Failure      500 {object} webutil.HTTPResponse "Internal server error"
// @Router       /api/settings [get]
func Settings(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	settingMain, err := queries.GetSettingByGroup[models.Main](c.Context(), db)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	settingSocial, err := queries.GetSettingByGroup[models.Social](c.Context(), db)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	settingPayment, err := queries.GetSettingByGroup[models.Payment](c.Context(), db)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	pages, _, err := db.ListPages(c.Context(), false, 0, 0)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	settingAccount, err := queries.GetSettingByGroup[models.Account](c.Context(), db)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	settingBranding, err := queries.GetSettingByGroup[models.Branding](c.Context(), db)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	settingSellerinfo, err := queries.GetSettingByGroup[models.Sellerinfo](c.Context(), db)
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	type repProduct struct {
		ID                 string `json:"id"`
		Name               string `json:"name"`
		URL                string `json:"url"`
		Amount             int    `json:"amount"`
		Image              string `json:"image"`
		Quantity           int    `json:"quantity"`
		HasVariants        bool   `json:"has_variants"`
		Active             bool   `json:"active"`
		ShopifyCategoryGID string `json:"shopify_category_gid,omitempty"`
	}
	baseURL := c.Scheme() + "://" + settingMain.Domain
	stubImage := baseURL + "/assets/img/noimage.png"
	repImage := func(p *models.Product) string {
		for _, f := range p.Images {
			if f.IsRepresentative {
				if f.URL != "" {
					return f.URL
				}
				if f.Name != "" {
					return "/uploads/" + f.Name + "." + f.Ext
				}
			}
		}
		if len(p.Images) > 0 {
			f := p.Images[0]
			if f.URL != "" {
				return f.URL
			}
			if f.Name != "" {
				return "/uploads/" + f.Name + "." + f.Ext
			}
		}
		return ""
	}
	repProducts := []repProduct{}
	for _, id := range []string{settingSellerinfo.RepresentativeProduct1, settingSellerinfo.RepresentativeProduct2, settingSellerinfo.RepresentativeProduct3} {
		if id == "" {
			continue
		}
		p, err := db.Product(c.Context(), true, id)
		if err != nil || p == nil {
			repProducts = append(repProducts, repProduct{ID: id})
			continue
		}
		img := repImage(p)
		if img == "" {
			img = stubImage
		}
		gid := ""
		if p.CategoryID != "" {
			if strings.HasPrefix(p.CategoryID, "gid://") {
				gid = p.CategoryID
			} else {
				gid = "gid://shopify/TaxonomyCategory/" + p.CategoryID
			}
		}
		repProducts = append(repProducts, repProduct{
			ID:                 p.ID,
			Name:               p.Name,
			URL:                baseURL + "/product/" + p.Slug,
			Amount:             p.Amount,
			Image:              img,
			Quantity:           p.Quantity,
			HasVariants:        p.HasVariants,
			Active:             p.Active,
			ShopifyCategoryGID: gid,
		})
	}

	cloudProvider := ""
	if info, pErr := showprovider.DetectProvider(); pErr == nil {
		cloudProvider = info.CompanyName
	}

	return webutil.Response(c, fiber.StatusOK, "Settings", map[string]any{
		"main": map[string]string{
			"site_name":              settingMain.SiteName,
			"domain":                 settingMain.Domain,
			"currency":               settingPayment.Currency,
			"footer_md":              settingMain.FooterMD,
			"date_time_format":       settingMain.DateTimeFormat,
			"cloud_service_provider": cloudProvider,
		},
		"socials": settingSocial,
		"pages":   pages,
		"payment": settingPayment,
		// Only the switch leaves the server. The same group also holds the
		// signing key for cabinet sessions, and the storefront has no business
		// knowing it — the response is built from the named field rather than
		// from the struct for exactly that reason.
		"account": map[string]any{
			"enabled": settingAccount.Enabled,
		},
		// The two marks the shop has uploaded, as addresses the storefront can
		// put in a src. Empty strings mean the built-in mark is still in use.
		"branding": map[string]any{
			"logo":    uploadURL(settingBranding.Logo),
			"favicon": uploadURL(settingBranding.Favicon),
			"tagline": settingBranding.Tagline,
		},
		"sellerinfo": map[string]any{
				"enabled":                 settingSellerinfo.Enabled,
				"business_name":           settingSellerinfo.BusinessName,
				"representative":          settingSellerinfo.Representative,
				"customer_service":        settingSellerinfo.CustomerService,
				"business_reg_number":     settingSellerinfo.BusinessRegNumber,
				"business_address":        settingSellerinfo.BusinessAddress,
				"ecommerce_license":       settingSellerinfo.EcommerceLicense,
				"email":                   settingSellerinfo.Email,
				"representative_products": repProducts,
			},
	})
}

// uploadURL turns a file name stored in the branding group into the address
// the storefront can put in a src. An empty name returns an empty string rather
// than "/uploads/", which would be a request for the directory.
//
// The name is a value the admin API validated as a bare file name, and the
// storefront only ever builds this address from it — it never composes a path
// from anything a visitor sent.
func uploadURL(name string) string {
	if name == "" {
		return ""
	}
	return "/uploads/" + name
}

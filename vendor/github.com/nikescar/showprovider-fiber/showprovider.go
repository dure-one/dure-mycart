// Package showprovider provides a GoFiber middleware that identifies the
// hosting provider of this server's external IP using a bundled Korea CIDR table.
package showprovider

import (
	"fmt"
	"sync"

	"github.com/gofiber/fiber/v3"
)

// Config configures the showprovider middleware.
type Config struct {
	// Header is the response header name. Defaults to "X-Provider".
	Header string
	// Resolver overrides the external-IP source. Useful for testing.
	Resolver ipResolver
	// Next skips the middleware when it returns true.
	Next func(fiber.Ctx) bool
}

// DefaultConfig is the default Config.
var DefaultConfig = Config{
	Header: "X-Provider",
}

// New returns a Fiber middleware that sets a response header with the hosting
// provider company name. The external IP is resolved once and cached.
func New(cfg ...Config) fiber.Handler {
	c := DefaultConfig
	if len(cfg) > 0 {
		if cfg[0].Header != "" {
			c.Header = cfg[0].Header
		}
		if cfg[0].Resolver != nil {
			c.Resolver = cfg[0].Resolver
		}
		if cfg[0].Next != nil {
			c.Next = cfg[0].Next
		}
	}
	if c.Resolver == nil {
		c.Resolver = defaultResolver{}
	}

	var (
		mu    sync.RWMutex
		info  ProviderInfo
		ready bool
	)

	getInfo := func() (ProviderInfo, error) {
		mu.RLock()
		if ready {
			v := info
			mu.RUnlock()
			return v, nil
		}
		mu.RUnlock()
		mu.Lock()
		defer mu.Unlock()
		if ready {
			return info, nil
		}
		v, err := detectProvider(c.Resolver)
		if err != nil {
			return ProviderInfo{}, err
		}
		info = v
		ready = true
		return info, nil
	}

	return func(ctx fiber.Ctx) error {
		if c.Next != nil && c.Next(ctx) {
			return ctx.Next()
		}
		v, err := getInfo()
		if err != nil {
			return fmt.Errorf("showprovider: %w", err)
		}
		ctx.Set(c.Header, v.CompanyName)
		return ctx.Next()
	}
}

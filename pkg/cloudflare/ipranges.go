package cloudflare

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

const rangesURL = "https://api.cloudflare.com/client/v4/ips"

// fallback is a static list of Cloudflare IP CIDRs (as of 2025).
// Used when the live fetch fails so the app still starts cleanly.
var fallback = []string{
	// IPv4
	"173.245.48.0/20",
	"103.21.244.0/22",
	"103.22.200.0/22",
	"103.31.4.0/22",
	"141.101.64.0/18",
	"108.162.192.0/18",
	"190.93.240.0/20",
	"188.114.96.0/20",
	"197.234.240.0/22",
	"198.41.128.0/17",
	"162.158.0.0/15",
	"104.16.0.0/13",
	"104.24.0.0/14",
	"172.64.0.0/13",
	"131.0.72.0/22",
	// IPv6
	"2400:cb00::/32",
	"2606:4700::/32",
	"2803:f800::/32",
	"2405:b500::/32",
	"2405:8100::/32",
	"2a06:98c0::/29",
	"2c0f:f248::/32",
}

type cfIPResponse struct {
	Result struct {
		IPv4CIDRs []string `json:"ipv4_cidrs"`
		IPv6CIDRs []string `json:"ipv6_cidrs"`
	} `json:"result"`
	Success bool `json:"success"`
}

// FetchRanges fetches Cloudflare's published IP CIDRs with a 10-second timeout.
// On any error it calls logWarn and returns the static fallback list.
func FetchRanges(logWarn func(string)) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rangesURL, nil)
	if err != nil {
		logWarn("cloudflare: build request: " + err.Error())
		return fallback
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logWarn("cloudflare: fetch ranges: " + err.Error())
		return fallback
	}
	defer resp.Body.Close()

	var data cfIPResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || !data.Success {
		msg := "cloudflare: parse response"
		if err != nil {
			msg += ": " + err.Error()
		}
		logWarn(msg)
		return fallback
	}

	ranges := make([]string, 0, len(data.Result.IPv4CIDRs)+len(data.Result.IPv6CIDRs))
	ranges = append(ranges, data.Result.IPv4CIDRs...)
	ranges = append(ranges, data.Result.IPv6CIDRs...)
	if len(ranges) == 0 {
		logWarn("cloudflare: empty IP range response, using fallback")
		return fallback
	}
	return ranges
}

// Fallback returns the static fallback IP range list (useful for tests).
func Fallback() []string {
	cp := make([]string, len(fallback))
	copy(cp, fallback)
	return cp
}

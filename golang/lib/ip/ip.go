package ipUtils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Struct to store IP Geolocation info
type IPInfo struct {
	City    string `json:"city"`
	Region  string `json:"region"`
	Country string `json:"country"`
	ISP     string `json:"isp"`
	Org     string `json:"org"`
	IP      string `json:"query"`
}

// GetIP extracts the user's real IP address from request headers and falls back to RemoteAddr.
func GetIP(r *http.Request) string {
	// Check common proxy headers in order
	headers := []string{
		"X-Forwarded-For",
		"X-Real-IP",
		"CF-Connecting-IP",
		"True-Client-IP",
	}

	for _, h := range headers {
		ip := r.Header.Get(h)
		if ip != "" {
			return strings.TrimSpace(strings.Split(ip, ",")[0])
		}
	}

	// Fallback: extract from RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}

// IsPrivateIP checks whether an IP address is from a private/internal range.
func IsPrivateIP(ip string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}

	privateBlocks := []*net.IPNet{
		{IP: net.IPv4(10, 0, 0, 0), Mask: net.CIDRMask(8, 32)},
		{IP: net.IPv4(172, 16, 0, 0), Mask: net.CIDRMask(12, 32)},
		{IP: net.IPv4(192, 168, 0, 0), Mask: net.CIDRMask(16, 32)},
		{IP: net.IPv4(127, 0, 0, 0), Mask: net.CIDRMask(8, 32)}, // loopback
		{IP: net.IPv4(169, 254, 0, 0), Mask: net.CIDRMask(16, 32)}, // link-local
	}

	for _, block := range privateBlocks {
		if block.Contains(parsedIP) {
			return true
		}
	}
	return false
}

// GetIPInfo fetches geolocation info for the given IP using ip-api.com
func GetIPInfo(ip string) (*IPInfo, error) {
	if ip == "" {
		return nil, errors.New("empty IP address")
	}

	// Skip lookup for local/private IPs
	if IsPrivateIP(ip) {
		return &IPInfo{
			IP:      ip,
			City:    "Local Network",
			Region:  "Private",
			Country: "N/A",
			ISP:     "Localhost",
			Org:     "Internal",
		}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	url := fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,region,city,isp,org,query,message", ip)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch IP info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var info IPInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	if info.City == "" && info.Region == "" {
		return nil, fmt.Errorf("IP lookup failed for %s", ip)
	}

	return &info, nil
}
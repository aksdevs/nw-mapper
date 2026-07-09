package integrations

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// GeoIPProvider defines the interface for geolocation services
type GeoIPProvider interface {
	LookupIP(ctx context.Context, ip string) (*GeoIPResult, error)
}

// ThreatIntelProvider defines the interface for threat intelligence services
type ThreatIntelProvider interface {
	CheckReputation(ctx context.Context, ip string) (*ReputationResult, error)
}

// GeoIPResult represents geolocation results
type GeoIPResult struct {
	IP           string
	Country      string
	CountryCode  string
	Region       string
	City         string
	Latitude     float64
	Longitude    float64
	ISP          string
	ASN          string
	Organization string
	Confidence   float64
	Source       string
}

// ReputationResult represents threat reputation data
type ReputationResult struct {
	IP          string
	Reputation  string // "clean", "suspicious", "malicious"
	ThreatLevel int    // 0-10 scale
	Categories  []string
	LastSeen    string
	Source      string
}

// IPInfoClient wraps ipinfo.io API
type IPInfoClient struct {
	token   string
	baseURL string
	client  *http.Client
}

// NewIPInfoClient creates a new IPInfo client
func NewIPInfoClient(token string) *IPInfoClient {
	return &IPInfoClient{
		token:   token,
		baseURL: "https://ipinfo.io/",
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// LookupIP performs geolocation lookup via ipinfo.io
func (i *IPInfoClient) LookupIP(ctx context.Context, ip string) (*GeoIPResult, error) {
	result := &GeoIPResult{
		IP:     ip,
		Source: "ipinfo.io",
	}

	url := fmt.Sprintf("%s%s/json", i.baseURL, ip)
	if i.token != "" {
		url += fmt.Sprintf("?token=%s", i.token)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result, err
	}

	resp, err := i.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("ipinfo API error: %d", resp.StatusCode)
	}

	var apiResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return result, err
	}

	// Parse response
	if country, ok := apiResp["country"].(string); ok {
		result.CountryCode = country
	}

	if region, ok := apiResp["region"].(string); ok {
		result.Region = region
	}

	if city, ok := apiResp["city"].(string); ok {
		result.City = city
	}

	if org, ok := apiResp["org"].(string); ok {
		result.Organization = org
		// Extract ASN from "AS1234 ISP Name" format
		parts := strings.Fields(org)
		if len(parts) > 0 && strings.HasPrefix(parts[0], "AS") {
			result.ASN = parts[0]
			result.ISP = strings.Join(parts[1:], " ")
		}
	}

	if loc, ok := apiResp["loc"].(string); ok {
		coords := strings.Split(loc, ",")
		if len(coords) == 2 {
			fmt.Sscanf(coords[0], "%f", &result.Latitude)
			fmt.Sscanf(coords[1], "%f", &result.Longitude)
		}
	}

	result.Confidence = 0.85
	return result, nil
}

// AbuseIPDBClient wraps AbuseIPDB threat intelligence API
type AbuseIPDBClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewAbuseIPDBClient creates a new AbuseIPDB client
func NewAbuseIPDBClient(apiKey string) *AbuseIPDBClient {
	return &AbuseIPDBClient{
		apiKey:  apiKey,
		baseURL: "https://api.abuseipdb.com/",
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// CheckReputation performs reputation check via AbuseIPDB
func (a *AbuseIPDBClient) CheckReputation(ctx context.Context, ip string) (*ReputationResult, error) {
	if a.apiKey == "" {
		return nil, fmt.Errorf("abuseIPDB API key not configured")
	}

	result := &ReputationResult{
		IP:     ip,
		Source: "abuseipdb",
	}

	url := fmt.Sprintf("%sapi/v2/check", a.baseURL)

	// Build request data
	body := strings.NewReader(fmt.Sprintf("ipAddress=%s&maxAgeInDays=90", ip))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return result, err
	}

	req.Header.Set("Key", a.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("abuseipdb API error: %d", resp.StatusCode)
	}

	var apiResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return result, err
	}

	result.Reputation = "clean"
	result.ThreatLevel = 0

	if data, ok := apiResp["data"].(map[string]interface{}); ok {
		if abuseScore, ok := data["abuseConfidenceScore"].(float64); ok {
			if abuseScore > 75 {
				result.Reputation = "malicious"
			} else if abuseScore > 25 {
				result.Reputation = "suspicious"
			}
			result.ThreatLevel = int(abuseScore) / 10
		}

		if reports, ok := data["totalReports"].(float64); ok && reports > 0 {
			result.Categories = append(result.Categories, fmt.Sprintf("%d reports", int(reports)))
		}
	}

	return result, nil
}

package roascalc_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/fsakbas/roascalc"
)

func TestSanitizeURL(t *testing.T) {
	rawURL := "https://212medya.com.tr/hizmetler/google-reklam-ajansi/?utm_source=google&utm_medium=cpc&utm_campaign=brand_search&gclid=CjwKCAiA_&email=user%40example.com&phone=05321234567&password=secretPassword123"

	report, err := roascalc.SanitizeURL(rawURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sanitized := report.SanitizedURL

	// Tracking parameters MUST be preserved
	if !strings.Contains(sanitized, "utm_source=google") {
		t.Errorf("missing utm_source in %s", sanitized)
	}
	if !strings.Contains(sanitized, "utm_medium=cpc") {
		t.Errorf("missing utm_medium in %s", sanitized)
	}
	if !strings.Contains(sanitized, "gclid=CjwKCAiA_") {
		t.Errorf("missing gclid in %s", sanitized)
	}

	// PII MUST be scrubbed
	if strings.Contains(sanitized, "user@example.com") || strings.Contains(sanitized, "user%40example.com") {
		t.Errorf("PII email leaked into sanitized URL: %s", sanitized)
	}
	if strings.Contains(sanitized, "05321234567") {
		t.Errorf("PII phone leaked into sanitized URL: %s", sanitized)
	}
	if strings.Contains(sanitized, "secretPassword123") {
		t.Errorf("PII password leaked into sanitized URL: %s", sanitized)
	}

	if len(report.Scrubbed) < 3 {
		t.Errorf("expected at least 3 scrubbed params, got %d", len(report.Scrubbed))
	}
}

func TestSanitizeURL_iOSIdentifiers(t *testing.T) {
	rawURL := "https://212medya.com.tr/?gbraid=0AAAAAD_xyz&wbraid=0AAAAAD_abc&fbclid=IwAR0123"
	report, err := roascalc.SanitizeURL(rawURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(report.SanitizedURL, "gbraid=0AAAAAD_xyz") {
		t.Errorf("gbraid stripped from URL: %s", report.SanitizedURL)
	}
	if !strings.Contains(report.SanitizedURL, "wbraid=0AAAAAD_abc") {
		t.Errorf("wbraid stripped from URL: %s", report.SanitizedURL)
	}
	if !strings.Contains(report.SanitizedURL, "fbclid=IwAR0123") {
		t.Errorf("fbclid stripped from URL: %s", report.SanitizedURL)
	}
}

func TestContainsPII(t *testing.T) {
	tests := []struct {
		val       string
		isPII     bool
		wantMatch string
	}{
		{"contact@212medya.com.tr", true, "email_detected"},
		{"05321112233", true, "phone_number_detected"},
		{"+905423334455", true, "phone_number_detected"},
		{"10000000146", true, "tckn_detected"},
		{"4532015112830366", true, "credit_card_detected"},
		{"regular_campaign_name_2026", false, ""},
		{"cpc", false, ""},
		{"", false, ""},
		{"10000000147", false, ""}, // Invalid TCKN checksum
	}

	for _, tt := range tests {
		t.Run(tt.val, func(t *testing.T) {
			gotPII, reason := roascalc.ContainsPII(tt.val)
			if gotPII != tt.isPII {
				t.Errorf("ContainsPII(%q) = %v (reason: %s), want %v", tt.val, gotPII, reason, tt.isPII)
			}
		})
	}
}

func TestSanitizeURL_Errors(t *testing.T) {
	if _, err := roascalc.SanitizeURL(""); err == nil {
		t.Errorf("expected error for empty URL")
	}
	if _, err := roascalc.SanitizeURL("   "); err == nil {
		t.Errorf("expected error for whitespace URL")
	}
	if _, err := roascalc.ExtractMarketingParams("http://[fe80::1%eth0-1]"); err == nil {
		// Test invalid URL parsing if applicable
	}
}

func TestExtractMarketingParams(t *testing.T) {
	rawURL := "https://212medya.com.tr/araclar/reklam-butcesi-roas-hesaplayici/?utm_source=linkedin&utm_medium=paid&gclid=test1234&random_junk=abc"
	params, err := roascalc.ExtractMarketingParams(rawURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if params["utm_source"] != "linkedin" {
		t.Errorf("expected utm_source linkedin, got %v", params["utm_source"])
	}
	if params["gclid"] != "test1234" {
		t.Errorf("expected gclid test1234, got %v", params["gclid"])
	}
	if _, exists := params["random_junk"]; exists {
		t.Errorf("unexpected non-marketing parameter retained")
	}
}

func ExampleSanitizeURL() {
	rawURL := "https://212medya.com.tr/hizmetler/google-reklam-ajansi/?utm_source=google&utm_medium=cpc&gclid=CjwKCAiA_&email=lead%40company.com"

	report, _ := roascalc.SanitizeURL(rawURL)
	fmt.Println("Sanitized:", report.SanitizedURL)
	// Output:
	// Sanitized: https://212medya.com.tr/hizmetler/google-reklam-ajansi/?gclid=CjwKCAiA_&utm_medium=cpc&utm_source=google
}

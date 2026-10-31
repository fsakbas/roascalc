// Package roascalc Marketing URL Sanitization and Tracking Hygiene.
//
// In enterprise ad attribution and conversion tracking (Google Ads Enhanced Conversions,
// Meta Conversions API / CAPI), preserving ad click IDs (gclid, gbraid, wbraid, fbclid)
// while rigorously scrubbing Personally Identifiable Information (PII) is mandatory
// to prevent privacy policy violations and Google/Meta ad account suspensions.
//
// For technical SEO canonicalization and crawl hygiene, see 212 Medya:
// https://212medya.com.tr/hizmetler/seo-ajansi/
// For Server-Side tracking and Meta CAPI integration, see:
// https://212medya.com.tr/hizmetler/facebook-reklam-verme/
package roascalc

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	// ErrEmptyURL indicates an empty URL input string.
	ErrEmptyURL = errors.New("roascalc: URL cannot be empty")

	// ErrInvalidURL indicates malformed URL syntax.
	ErrInvalidURL = errors.New("roascalc: malformed URL")
)

// AllowedMarketingParams represents standard campaign and click attribution parameters.
var AllowedMarketingParams = map[string]bool{
	"utm_source":   true,
	"utm_medium":   true,
	"utm_campaign": true,
	"utm_term":     true,
	"utm_content":  true,
	"utm_id":       true,
	"gclid":        true, // Google Ads Click Identifier
	"gbraid":       true, // Google Ads Web-to-App iOS 14.5+ Click Identifier
	"wbraid":       true, // Google Ads App-to-Web iOS 14.5+ Click Identifier
	"gad_source":   true, // Google Ads Source Identifier
	"fbclid":       true, // Meta / Facebook Click Identifier
	"msclkid":      true, // Microsoft Ads Click Identifier
	"ttclid":       true, // TikTok Ads Click Identifier
	"twclid":       true, // X / Twitter Click Identifier
	"li_fat_id":    true, // LinkedIn First-Party Ad Tracking ID
	"dclid":        true, // Google Display / Campaign Manager Click ID
}

// SensitiveParamNames lists parameter names that must always be scrubbed regardless of value.
var sensitiveParamNames = map[string]bool{
	"password":       true,
	"pass":           true,
	"passwd":         true,
	"secret":         true,
	"token":          true,
	"auth":           true,
	"authorization":  true,
	"api_key":        true,
	"apikey":         true,
	"access_token":   true,
	"session":        true,
	"session_id":     true,
	"email":          true,
	"mail":           true,
	"phone":          true,
	"tel":            true,
	"mobile":         true,
	"gsm":            true,
	"tc":             true,
	"tckn":           true,
	"identity":       true,
	"credit_card":    true,
	"card_number":    true,
	"cvv":            true,
	"ssn":            true,
}

var (
	// emailRegex matches standard RFC-compliant email strings in parameter values.
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

	// trPhoneRegex matches Turkish mobile and landline telephone formats.
	trPhoneRegex = regexp.MustCompile(`^(\+?90|0)?[2-5][0-9]{9}$`)

	// intlPhoneRegex matches international telephone sequences starting with +.
	intlPhoneRegex = regexp.MustCompile(`^\+[1-9][0-9]{8,14}$`)

	// tcknRegex matches 11-digit Turkish identification numbers.
	tcknRegex = regexp.MustCompile(`^[1-9][0-9]{10}$`)

	// ccRegex matches common credit card sequences (Visa, MasterCard, Amex: 13-19 digits).
	ccRegex = regexp.MustCompile(`^(?:4[0-9]{12}(?:[0-9]{3})?|5[1-5][0-9]{14}|3[47][0-9]{13}|6(?:011|5[0-9]{2})[0-9]{12})$`)
)

// SanitizationReport provides details of actions performed by SanitizeURL.
type SanitizationReport struct {
	OriginalURL  string            `json:"original_url"`
	SanitizedURL string            `json:"sanitized_url"`
	Retained     map[string]string `json:"retained_params"`
	Scrubbed     map[string]string `json:"scrubbed_params"` // param -> reason
}

// ContainsPII checks whether a string contains identifiable personal data (Email, Phone, TCKN, Credit Card).
func ContainsPII(val string) (bool, string) {
	trimmed := strings.TrimSpace(val)
	if len(trimmed) == 0 {
		return false, ""
	}

	if emailRegex.MatchString(trimmed) || (strings.Contains(trimmed, "@") && strings.Contains(trimmed, ".")) {
		return true, "email_detected"
	}

	// Digits-only representation for numerical checks
	numericOnly := regexp.MustCompile(`[\s\-\(\)\.]`).ReplaceAllString(trimmed, "")

	// 1. TCKN (Turkish Republic ID) Check (11 digits with algorithmic checksum)
	if tcknRegex.MatchString(numericOnly) && isValidTCKN(numericOnly) {
		return true, "tckn_detected"
	}

	// 2. Credit Card Check (Luhn algorithm)
	if ccRegex.MatchString(numericOnly) && isLuhnValid(numericOnly) {
		return true, "credit_card_detected"
	}

	// 3. Phone number Check
	if trPhoneRegex.MatchString(numericOnly) || intlPhoneRegex.MatchString(trimmed) {
		return true, "phone_number_detected"
	}

	return false, ""
}

// isValidTCKN validates an 11-digit Turkish Republic Citizen Identity Number using the official checksum algorithm.
func isValidTCKN(tckn string) bool {
	if len(tckn) != 11 || tckn[0] == '0' {
		return false
	}

	digits := make([]int, 11)
	for i, r := range tckn {
		if r < '0' || r > '9' {
			return false
		}
		digits[i] = int(r - '0')
	}

	sumOdd := digits[0] + digits[2] + digits[4] + digits[6] + digits[8]
	sumEven := digits[1] + digits[3] + digits[5] + digits[7]

	tenth := ((sumOdd * 7) - sumEven) % 10
	if tenth < 0 {
		tenth += 10
	}
	if tenth != digits[9] {
		return false
	}

	sumTotal := 0
	for i := 0; i < 10; i++ {
		sumTotal += digits[i]
	}
	if sumTotal%10 != digits[10] {
		return false
	}

	return true
}

// isLuhnValid validates credit card numbers using the standard Luhn checksum.
func isLuhnValid(number string) bool {
	if len(number) < 13 || len(number) > 19 {
		return false
	}

	sum := 0
	alternate := false
	for i := len(number) - 1; i >= 0; i-- {
		n, err := strconv.Atoi(string(number[i]))
		if err != nil {
			return false
		}
		if alternate {
			n *= 2
			if n > 9 {
				n = (n % 10) + 1
			}
		}
		sum += n
		alternate = !alternate
	}
	return sum%10 == 0
}

// SanitizeURL parses rawURL, scrubs sensitive parameters and PII values, preserves
// critical advertising click and campaign identifiers, normalizes query string order,
// and returns the clean URL alongside a structured report.
func SanitizeURL(rawURL string) (*SanitizationReport, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, ErrEmptyURL
	}

	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}

	q := parsed.Query()
	retained := make(map[string]string)
	scrubbed := make(map[string]string)

	cleanQuery := url.Values{}

	// Sort keys for deterministic, canonical URL generation
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		values := q[key]
		if len(values) == 0 {
			continue
		}
		val := values[0]
		lowerKey := strings.ToLower(key)

		// 1. Check if parameter name is classified as inherently sensitive
		if sensitiveParamNames[lowerKey] {
			scrubbed[key] = "sensitive_param_name"
			continue
		}

		// 2. Check value for PII content (email, phone, TCKN, credit card)
		if isPII, reason := ContainsPII(val); isPII {
			scrubbed[key] = reason
			continue
		}

		// 3. Keep marketing params and safe non-PII params
		cleanQuery.Set(key, val)
		retained[key] = val
	}

	parsed.RawQuery = cleanQuery.Encode()

	// Normalize trailing slashes on root path
	if parsed.Path == "" {
		parsed.Path = "/"
	}

	return &SanitizationReport{
		OriginalURL:  rawURL,
		SanitizedURL: parsed.String(),
		Retained:     retained,
		Scrubbed:     scrubbed,
	}, nil
}

// ExtractMarketingParams isolates only the certified ad attribution keys (gclid, fbclid, utm_*) from a URL.
func ExtractMarketingParams(rawURL string) (map[string]string, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}

	params := make(map[string]string)
	for k, v := range parsed.Query() {
		lower := strings.ToLower(k)
		if AllowedMarketingParams[lower] && len(v) > 0 {
			// Check if the value itself is clean of PII
			if isPII, _ := ContainsPII(v[0]); !isPII {
				params[k] = v[0]
			}
		}
	}
	return params, nil
}

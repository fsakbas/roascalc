// Package roascalc Turkish Google Ads CPC benchmarks by sector.
//
// Data: Türkiye Google Ads TBM Endeksi 2026-12 (212 Medya, CC BY 4.0),
// https://212medya.com.tr/google-ads-tbm-endeksi/
//
// Method: Google Ads Keyword Planner historical metrics for Turkey (geo 2792),
// Turkish (1037), Google Search. Each sector is a fixed basket of 8 commercial
// keywords. AvgCPCTRY is the search-volume-weighted average CPC reported by
// Keyword Planner; MedianCPCTRY is the median across the basket. Values are TRY,
// excluding VAT. Keyword Planner figures are estimates, not auction results.
package roascalc

import (
	"errors"
	"fmt"
	"strings"
)

// BenchmarkPeriod is the index month the embedded benchmarks come from.
const BenchmarkPeriod = "2026-12"

// BenchmarkSource is the canonical page of the embedded dataset.
const BenchmarkSource = "https://212medya.com.tr/google-ads-tbm-endeksi/"

var (
	// ErrSectorNotFound indicates the requested sector identifier does not exist.
	ErrSectorNotFound = errors.New("roascalc: sector benchmark not found")
)

// SectorBenchmark holds Keyword Planner CPC metrics for one sector basket.
type SectorBenchmark struct {
	ID                  string  `json:"id"`
	Name                string  `json:"name"`
	AvgCPCTRY           float64 `json:"avg_cpc_try"`
	MedianCPCTRY        float64 `json:"median_cpc_try"`
	TopOfPageBidLowTRY  float64 `json:"top_of_page_bid_low_try"`
	TopOfPageBidHighTRY float64 `json:"top_of_page_bid_high_try"`
	MonthlySearches     int     `json:"monthly_searches"`
	YoYSearchChangePct  float64 `json:"yoy_search_change_pct"`
}

var benchmarks = []SectorBenchmark{
	{ID: "egitim-kurs", Name: "Eğitim ve Kurslar", AvgCPCTRY: 344.32, MedianCPCTRY: 84.4, TopOfPageBidLowTRY: 49.06, TopOfPageBidHighTRY: 488.46, MonthlySearches: 65660, YoYSearchChangePct: 18.6},
	{ID: "dijital-ajans", Name: "Dijital Pazarlama Hizmetleri", AvgCPCTRY: 256.75, MedianCPCTRY: 327.84, TopOfPageBidLowTRY: 72.13, TopOfPageBidHighTRY: 952.25, MonthlySearches: 46380, YoYSearchChangePct: -19},
	{ID: "nakliyat", Name: "Nakliyat ve Lojistik", AvgCPCTRY: 218.64, MedianCPCTRY: 175.15, TopOfPageBidLowTRY: 61.44, TopOfPageBidHighTRY: 262.62, MonthlySearches: 167920, YoYSearchChangePct: 4},
	{ID: "yazilim-b2b", Name: "B2B Yazılım ve SaaS", AvgCPCTRY: 156.81, MedianCPCTRY: 268.36, TopOfPageBidLowTRY: 27.8, TopOfPageBidHighTRY: 218.45, MonthlySearches: 87330, YoYSearchChangePct: -20.1},
	{ID: "temizlik-ev-hizmetleri", Name: "Temizlik ve Ev Hizmetleri", AvgCPCTRY: 104.61, MedianCPCTRY: 106.91, TopOfPageBidLowTRY: 30.63, TopOfPageBidHighTRY: 118.9, MonthlySearches: 268500, YoYSearchChangePct: 2.3},
	{ID: "estetik-sac-ekimi", Name: "Estetik, Saç Ekimi ve Medikal Güzellik", AvgCPCTRY: 83.85, MedianCPCTRY: 77.62, TopOfPageBidLowTRY: 18.63, TopOfPageBidHighTRY: 104.65, MonthlySearches: 143600, YoYSearchChangePct: -10.7},
	{ID: "isg-belgelendirme", Name: "İSG (OSGB) ve Belgelendirme", AvgCPCTRY: 70, MedianCPCTRY: 85.35, TopOfPageBidLowTRY: 19.07, TopOfPageBidHighTRY: 83.57, MonthlySearches: 35680, YoYSearchChangePct: -19.8},
	{ID: "oto-servis", Name: "Oto Servis ve Bakım", AvgCPCTRY: 68.22, MedianCPCTRY: 36.76, TopOfPageBidLowTRY: 30.56, TopOfPageBidHighTRY: 129.43, MonthlySearches: 116480, YoYSearchChangePct: 11.5},
	{ID: "psikolog-diyetisyen", Name: "Psikolog ve Diyetisyen", AvgCPCTRY: 66.24, MedianCPCTRY: 66.79, TopOfPageBidLowTRY: 19.31, TopOfPageBidHighTRY: 78.59, MonthlySearches: 124900, YoYSearchChangePct: -12.6},
	{ID: "sigorta-finans", Name: "Sigorta ve Finans", AvgCPCTRY: 61.12, MedianCPCTRY: 74.81, TopOfPageBidLowTRY: 19.41, TopOfPageBidHighTRY: 57.31, MonthlySearches: 646100, YoYSearchChangePct: -25.3},
	{ID: "dis-klinigi", Name: "Diş Klinikleri", AvgCPCTRY: 43.33, MedianCPCTRY: 41.66, TopOfPageBidLowTRY: 15.76, TopOfPageBidHighTRY: 90.43, MonthlySearches: 177800, YoYSearchChangePct: 0.6},
	{ID: "yangin-guvenlik", Name: "Yangın ve Güvenlik Ekipmanları", AvgCPCTRY: 39.4, MedianCPCTRY: 50.47, TopOfPageBidLowTRY: 10.03, TopOfPageBidHighTRY: 80.25, MonthlySearches: 87800, YoYSearchChangePct: -21.4},
	{ID: "organizasyon", Name: "Düğün ve Organizasyon", AvgCPCTRY: 28.25, MedianCPCTRY: 27.88, TopOfPageBidLowTRY: 9.76, TopOfPageBidHighTRY: 44.65, MonthlySearches: 114800, YoYSearchChangePct: -10},
	{ID: "turizm-otel", Name: "Turizm ve Konaklama", AvgCPCTRY: 24.37, MedianCPCTRY: 21.51, TopOfPageBidLowTRY: 8.39, TopOfPageBidHighTRY: 28.93, MonthlySearches: 809200, YoYSearchChangePct: 1},
	{ID: "spor-salonu", Name: "Spor Salonu ve Pilates", AvgCPCTRY: 22.95, MedianCPCTRY: 23.11, TopOfPageBidLowTRY: 13.08, TopOfPageBidHighTRY: 57.45, MonthlySearches: 440800, YoYSearchChangePct: 5.3},
	{ID: "kuafor-guzellik", Name: "Kuaför ve Güzellik Salonları", AvgCPCTRY: 21.92, MedianCPCTRY: 24.2, TopOfPageBidLowTRY: 11.06, TopOfPageBidHighTRY: 47.13, MonthlySearches: 436600, YoYSearchChangePct: 6.5},
	{ID: "veteriner-pet", Name: "Veteriner ve Evcil Hayvan", AvgCPCTRY: 19.2, MedianCPCTRY: 22.88, TopOfPageBidLowTRY: 7.46, TopOfPageBidHighTRY: 26.9, MonthlySearches: 523700, YoYSearchChangePct: -0.1},
	{ID: "insaat-tadilat", Name: "İnşaat, Tadilat ve İç Mimarlık", AvgCPCTRY: 18.19, MedianCPCTRY: 43.98, TopOfPageBidLowTRY: 4.8, TopOfPageBidHighTRY: 26.26, MonthlySearches: 208480, YoYSearchChangePct: -21.9},
	{ID: "e-ticaret", Name: "E-ticaret ve Perakende", AvgCPCTRY: 12.91, MedianCPCTRY: 10.11, TopOfPageBidLowTRY: 3.72, TopOfPageBidHighTRY: 14.74, MonthlySearches: 339200, YoYSearchChangePct: -12.2},
	{ID: "emlak", Name: "Emlak ve Konut Projeleri", AvgCPCTRY: 6.94, MedianCPCTRY: 13.3, TopOfPageBidLowTRY: 1.47, TopOfPageBidHighTRY: 11.17, MonthlySearches: 180390, YoYSearchChangePct: -14.4},
}

// ListBenchmarks returns a copy of all sector benchmarks.
func ListBenchmarks() []SectorBenchmark {
	out := make([]SectorBenchmark, len(benchmarks))
	copy(out, benchmarks)
	return out
}

// BenchmarkIDs returns the string IDs of all available sector benchmarks.
func BenchmarkIDs() []string {
	ids := make([]string, len(benchmarks))
	for i, b := range benchmarks {
		ids[i] = b.ID
	}
	return ids
}

// GetBenchmark returns the benchmark for the requested sector ID.
// Case-insensitive and trims whitespace.
func GetBenchmark(sectorID string) (SectorBenchmark, error) {
	norm := strings.ToLower(strings.TrimSpace(sectorID))
	for _, b := range benchmarks {
		if strings.ToLower(b.ID) == norm {
			return b, nil
		}
	}
	return SectorBenchmark{}, fmt.Errorf("%w: %q (available: %v)", ErrSectorNotFound, sectorID, BenchmarkIDs())
}

// ComparisonResult compares an advertiser's actual CPC with the sector basket.
type ComparisonResult struct {
	SectorID          string  `json:"sector_id"`
	SectorName        string  `json:"sector_name"`
	Period            string  `json:"period"`
	ActualCPC         float64 `json:"actual_cpc"`
	MedianCPC         float64 `json:"median_cpc"`
	AvgCPC            float64 `json:"avg_cpc"`
	DiffFromMedianPct float64 `json:"diff_from_median_pct"`
	TopOfPageBidLow   float64 `json:"top_of_page_bid_low"`
	TopOfPageBidHigh  float64 `json:"top_of_page_bid_high"`
	Position          string  `json:"position"`
	Source            string  `json:"source"`
}

// CompareWithBenchmark places an actual CPC against the sector's Keyword Planner
// top-of-page bid range. Position is BELOW_RANGE, IN_RANGE or ABOVE_RANGE.
func CompareWithBenchmark(sectorID string, actualCPC float64) (*ComparisonResult, error) {
	if actualCPC <= 0 {
		return nil, fmt.Errorf("%w: actualCPC must be positive", ErrZeroOrNegative)
	}
	bm, err := GetBenchmark(sectorID)
	if err != nil {
		return nil, err
	}
	pos := "IN_RANGE"
	switch {
	case actualCPC < bm.TopOfPageBidLowTRY:
		pos = "BELOW_RANGE"
	case actualCPC > bm.TopOfPageBidHighTRY:
		pos = "ABOVE_RANGE"
	}
	return &ComparisonResult{
		SectorID:          bm.ID,
		SectorName:        bm.Name,
		Period:            BenchmarkPeriod,
		ActualCPC:         roundTo(actualCPC, 2),
		MedianCPC:         bm.MedianCPCTRY,
		AvgCPC:            bm.AvgCPCTRY,
		DiffFromMedianPct: roundTo((actualCPC-bm.MedianCPCTRY)/bm.MedianCPCTRY*100.0, 1),
		TopOfPageBidLow:   bm.TopOfPageBidLowTRY,
		TopOfPageBidHigh:  bm.TopOfPageBidHighTRY,
		Position:          pos,
		Source:            BenchmarkSource,
	}, nil
}

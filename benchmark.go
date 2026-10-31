// Package roascalc Turkish Digital Advertising Sector Benchmarks (2026).
//
// Provides empirical Cost Per Click (Google Ads CPC), Cost Per Lead (Meta Ads CPL),
// Conversion Rates, Target ROAS, and recommended monthly advertising budgets
// across 20 verified Turkish industry verticals.
//
// Sourced from empirical campaign data published by 212 Medya:
// https://212medya.com.tr
package roascalc

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrSectorNotFound indicates the requested sector identifier does not exist.
	ErrSectorNotFound = errors.New("roascalc: sector benchmark not found")
)

// SectorBenchmark encapsulates commercial advertising performance averages for an industry.
type SectorBenchmark struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	GoogleAdsAvgCPCTRY   float64 `json:"google_ads_avg_cpc_try"`
	MetaAdsAvgCPLTRY     float64 `json:"meta_ads_avg_cpl_try"`
	AvgConversionRatePct float64 `json:"avg_conversion_rate_pct"`
	TargetROAS           float64 `json:"target_roas"`
	RecommendedMinBudget float64 `json:"recommended_min_budget_try"`
	ServiceURL           string  `json:"service_url"`
}

// benchmarks stores the canonical 20 Turkish industry vertical dataset.
var benchmarks = []SectorBenchmark{
	{
		ID:                   "saglik-turizmi-sac-estetik",
		Name:                 "Sağlık Turizmi (Saç Ekimi & Estetik — UK/DE/GCC)",
		GoogleAdsAvgCPCTRY:   185.0,
		MetaAdsAvgCPLTRY:     640.0,
		AvgConversionRatePct: 6.2,
		TargetROAS:           7.5,
		RecommendedMinBudget: 75000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/saglik-turizmi-reklam-ajansi/",
	},
	{
		ID:                   "saglik-turizmi-dis-implant",
		Name:                 "Diş Polikliniği & İmplant Sağlık Turizmi (Avrupa)",
		GoogleAdsAvgCPCTRY:   165.0,
		MetaAdsAvgCPLTRY:     580.0,
		AvgConversionRatePct: 6.8,
		TargetROAS:           8.0,
		RecommendedMinBudget: 65000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/saglik-turizmi-reklam-ajansi/",
	},
	{
		ID:                   "e-ticaret-moda-tekstil",
		Name:                 "E-Ticaret Moda & Tekstil (PMax + Meta Advantage+)",
		GoogleAdsAvgCPCTRY:   16.5,
		MetaAdsAvgCPLTRY:     135.0,
		AvgConversionRatePct: 3.6,
		TargetROAS:           7.2,
		RecommendedMinBudget: 45000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/eticaret-danismanligi/",
	},
	{
		ID:                   "e-ticaret-elektronik-aksesuar",
		Name:                 "E-Ticaret Elektronik, Telefon Aksesuarı & Beyaz Eşya",
		GoogleAdsAvgCPCTRY:   22.0,
		MetaAdsAvgCPLTRY:     160.0,
		AvgConversionRatePct: 3.1,
		TargetROAS:           6.4,
		RecommendedMinBudget: 50000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/eticaret-danismanligi/",
	},
	{
		ID:                   "e-ticaret-ev-mobilya",
		Name:                 "E-Ticaret Ev, Bahçe, Mobilya & Dekorasyon",
		GoogleAdsAvgCPCTRY:   26.5,
		MetaAdsAvgCPLTRY:     180.0,
		AvgConversionRatePct: 2.8,
		TargetROAS:           6.0,
		RecommendedMinBudget: 45000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/eticaret-danismanligi/",
	},
	{
		ID:                   "b2b-makine-sanayi-ihracat",
		Name:                 "B2B Makine İmalatı, CNC & Endüstriyel Sanayi İhracatı",
		GoogleAdsAvgCPCTRY:   98.0,
		MetaAdsAvgCPLTRY:     520.0,
		AvgConversionRatePct: 4.6,
		TargetROAS:           9.5,
		RecommendedMinBudget: 60000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/yurtdisina-reklam-verme/",
	},
	{
		ID:                   "b2b-savunma-havacilik",
		Name:                 "Savunma Sanayii, Havacılık & Hassas Talaşlı İmalat Tedarik",
		GoogleAdsAvgCPCTRY:   115.0,
		MetaAdsAvgCPLTRY:     610.0,
		AvgConversionRatePct: 4.2,
		TargetROAS:           10.0,
		RecommendedMinBudget: 70000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/yurtdisina-reklam-verme/",
	},
	{
		ID:                   "b2b-kimya-plastik-ambalaj",
		Name:                 "Kimya, Plastik Hammadde & Ambalaj Sanayi",
		GoogleAdsAvgCPCTRY:   85.0,
		MetaAdsAvgCPLTRY:     440.0,
		AvgConversionRatePct: 5.1,
		TargetROAS:           8.8,
		RecommendedMinBudget: 50000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/yurtdisina-reklam-verme/",
	},
	{
		ID:                   "doktor-ozel-muayenehane",
		Name:                 "Doktor Muayenehanesi (KBB, Kadın Doğum, Ortopedi, Göz)",
		GoogleAdsAvgCPCTRY:   68.0,
		MetaAdsAvgCPLTRY:     280.0,
		AvgConversionRatePct: 8.5,
		TargetROAS:           6.5,
		RecommendedMinBudget: 35000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/doktor-klinik-web-sitesi-yazilimi/",
	},
	{
		ID:                   "dis-poliklinigi-yurtici",
		Name:                 "Ağız ve Diş Sağlığı Polikliniği (Yurt İçi Hasta Kabulü)",
		GoogleAdsAvgCPCTRY:   58.0,
		MetaAdsAvgCPLTRY:     240.0,
		AvgConversionRatePct: 9.0,
		TargetROAS:           7.0,
		RecommendedMinBudget: 30000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/doktor-klinik-web-sitesi-yazilimi/",
	},
	{
		ID:                   "ozel-hastane-cerrahi-tip",
		Name:                 "Özel Hastane, Tıp Merkezi & Acil Cerrahi",
		GoogleAdsAvgCPCTRY:   78.0,
		MetaAdsAvgCPLTRY:     340.0,
		AvgConversionRatePct: 8.0,
		TargetROAS:           6.8,
		RecommendedMinBudget: 50000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/doktor-klinik-web-sitesi-yazilimi/",
	},
	{
		ID:                   "hukuk-avukat-ceza-ticaret",
		Name:                 "Avukat, Hukuk Bürosu (Ceza, Ticaret, İş Hukuku)",
		GoogleAdsAvgCPCTRY:   74.0,
		MetaAdsAvgCPLTRY:     320.0,
		AvgConversionRatePct: 7.4,
		TargetROAS:           6.0,
		RecommendedMinBudget: 30000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/avukat-hukuk-burosu-web-sitesi-yazilimi/",
	},
	{
		ID:                   "mali-musavirlik-kurumsal-danismanlik",
		Name:                 "Kurumsal Mali Müşavirlik, Bağımsız Denetim & Danışmanlık",
		GoogleAdsAvgCPCTRY:   62.0,
		MetaAdsAvgCPLTRY:     290.0,
		AvgConversionRatePct: 7.0,
		TargetROAS:           6.5,
		RecommendedMinBudget: 25000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/avukat-hukuk-burosu-web-sitesi-yazilimi/",
	},
	{
		ID:                   "emlak-konut-projesi-insaat",
		Name:                 "Gayrimenkul Projeleri, Lüks Konut & İnşaat Pazarlaması",
		GoogleAdsAvgCPCTRY:   58.0,
		MetaAdsAvgCPLTRY:     330.0,
		AvgConversionRatePct: 5.2,
		TargetROAS:           8.6,
		RecommendedMinBudget: 50000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/emlak-web-sitesi-crm-yazilimi/",
	},
	{
		ID:                   "emlak-ofisi-ticari-gayrimenkul",
		Name:                 "Emlak Ofisi, Arsa & Ticari Gayrimenkul Kiralama/Satış",
		GoogleAdsAvgCPCTRY:   48.0,
		MetaAdsAvgCPLTRY:     270.0,
		AvgConversionRatePct: 5.8,
		TargetROAS:           7.8,
		RecommendedMinBudget: 35000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/emlak-web-sitesi-crm-yazilimi/",
	},
	{
		ID:                   "oto-servis-periyodik-bakim",
		Name:                 "Oto Servis, Özel Servis & Motor Periyodik Bakım",
		GoogleAdsAvgCPCTRY:   38.0,
		MetaAdsAvgCPLTRY:     190.0,
		AvgConversionRatePct: 11.2,
		TargetROAS:           7.2,
		RecommendedMinBudget: 30000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/oto-servis-ekspertiz-yikama-yazilimi/",
	},
	{
		ID:                   "oto-ekspertiz-ppf-kaplama",
		Name:                 "Oto Ekspertiz, PPF Şeffaf Folyo Kaplama & Seramik",
		GoogleAdsAvgCPCTRY:   44.0,
		MetaAdsAvgCPLTRY:     210.0,
		AvgConversionRatePct: 10.8,
		TargetROAS:           7.5,
		RecommendedMinBudget: 28000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/oto-servis-ekspertiz-yikama-yazilimi/",
	},
	{
		ID:                   "psikolog-diyetisyen-terapi",
		Name:                 "Psikolog, Terapi Merkezi, Psikiyatri & Diyetisyen Kliniği",
		GoogleAdsAvgCPCTRY:   46.0,
		MetaAdsAvgCPLTRY:     215.0,
		AvgConversionRatePct: 9.1,
		TargetROAS:           5.8,
		RecommendedMinBudget: 25000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/psikolog-web-sitesi-yazilimi/",
	},
	{
		ID:                   "guzellik-merkezi-lazer-kuafor",
		Name:                 "Güzellik Merkezi, Lazer Epilasyon, Estetik Salonu & Kuaför",
		GoogleAdsAvgCPCTRY:   32.0,
		MetaAdsAvgCPLTRY:     160.0,
		AvgConversionRatePct: 10.4,
		TargetROAS:           6.2,
		RecommendedMinBudget: 25000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/kuafor-guzellik-salonu-web-sitesi-yazilimi/",
	},
	{
		ID:                   "saas-b2b-yazilim-mobil-app",
		Name:                 "SaaS, B2B Bulut Yazılım & Mobil Uygulama (iOS / Android)",
		GoogleAdsAvgCPCTRY:   82.0,
		MetaAdsAvgCPLTRY:     270.0,
		AvgConversionRatePct: 5.9,
		TargetROAS:           6.9,
		RecommendedMinBudget: 50000.0,
		ServiceURL:           "https://212medya.com.tr/hizmetler/mobil-uygulama-gelistirme/",
	},
}

// ListBenchmarks returns a slice of all 20 Turkish industry vertical benchmarks.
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

// GetBenchmark returns the benchmark profile for the requested sector ID.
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

// ComparisonResult encapsulates performance evaluation against sectoral averages.
type ComparisonResult struct {
	SectorID            string  `json:"sector_id"`
	SectorName          string  `json:"sector_name"`
	ActualCPC           float64 `json:"actual_cpc"`
	BenchmarkCPC        float64 `json:"benchmark_cpc"`
	CPCDifferencePct    float64 `json:"cpc_diff_pct"`
	ActualROAS          float64 `json:"actual_roas"`
	BenchmarkROAS       float64 `json:"benchmark_roas"`
	ROASDifferencePct   float64 `json:"roas_diff_pct"`
	PerformanceRating   string  `json:"performance_rating"`
	OptimizationAdvice  string  `json:"optimization_advice"`
	ConsultationURL     string  `json:"consultation_url"`
}

// CompareWithBenchmark evaluates an advertiser's actual CPC and ROAS against industry averages.
func CompareWithBenchmark(sectorID string, actualCPC, actualROAS float64) (*ComparisonResult, error) {
	if actualCPC <= 0 || actualROAS <= 0 {
		return nil, fmt.Errorf("%w: actualCPC and actualROAS must be positive", ErrZeroOrNegative)
	}

	bm, err := GetBenchmark(sectorID)
	if err != nil {
		return nil, err
	}

	cpcDiff := ((actualCPC - bm.GoogleAdsAvgCPCTRY) / bm.GoogleAdsAvgCPCTRY) * 100.0
	roasDiff := ((actualROAS - bm.TargetROAS) / bm.TargetROAS) * 100.0

	var rating string
	var advice string

	switch {
	case roasDiff >= 15.0 && cpcDiff <= 0.0:
		rating = "EXCELLENT"
		advice = "Performance is substantially outperforming industry averages. Scale budget while monitoring marginal ROAS efficiency."
	case roasDiff >= 0.0:
		rating = "HEALTHY"
		advice = "ROAS exceeds industry benchmark. Consider auditing Quality Scores and negative keywords to lower CPC further."
	case roasDiff >= -20.0:
		rating = "MODERATE"
		advice = "Performance is slightly trailing sector benchmarks. Optimize landing page conversion rate and test Ad Rank bidding."
	default:
		rating = "CRITICAL_ATTENTION_NEEDED"
		advice = "Substantially trailing sector benchmark. Review Quality Score multipliers, search query terms, and Conversion Tracking hygiene."
	}

	return &ComparisonResult{
		SectorID:           bm.ID,
		SectorName:         bm.Name,
		ActualCPC:          roundTo(actualCPC, 2),
		BenchmarkCPC:       roundTo(bm.GoogleAdsAvgCPCTRY, 2),
		CPCDifferencePct:   roundTo(cpcDiff, 1),
		ActualROAS:         roundTo(actualROAS, 2),
		BenchmarkROAS:      roundTo(bm.TargetROAS, 2),
		ROASDifferencePct:  roundTo(roasDiff, 1),
		PerformanceRating:  rating,
		OptimizationAdvice: advice,
		ConsultationURL:    bm.ServiceURL,
	}, nil
}

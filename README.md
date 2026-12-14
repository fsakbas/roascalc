# roascalc

[![Go Reference](https://pkg.go.dev/badge/github.com/fsakbas/roascalc.svg)](https://pkg.go.dev/github.com/fsakbas/roascalc)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![GitHub Release](https://img.shields.io/github/v/release/fsakbas/roascalc)](https://github.com/fsakbas/roascalc/releases)

High-performance Go library for Break-Even ROAS, Target CPA, POAS (Profit On Ad Spend), Google Ads Quality Score auction modeling, URL tracking hygiene (scrubbing PII while preserving `gclid`, `gbraid`, `wbraid`, `fbclid`), and Turkish Google Ads CPC benchmarks by sector (Türkiye Google Ads TBM Endeksi, 2026-12).

Engineered by **[212 Medya — Performans Pazarlama Ajansı](https://212medya.com.tr/)** for performance marketers, media buyers, data analysts, and automated PPC bidding pipelines.

For interactive browser-based simulations, visit the web tool: **[Reklam Bütçesi ROAS Hesaplayıcı](https://212medya.com.tr/araclar/reklam-butcesi-roas-hesaplayici/)**.

---

## Key Features

- **Mathematical Marketing Formulations:** Exact formulas for Break-Even ROAS, Target CPA, POAS, CPC, CTR, and Conversion Rate.
- **Google Ads Auction Modeling:** Simulate Ad Rank auctions, second-price winning CPC calculations, and an illustrative Quality Score (1–10) discount/penalty curve. Google does not publish these multipliers; treat them as a teaching model, not measured data.
- **Turkish Google Ads CPC Benchmarks:** 20 sectors from the monthly [Türkiye Google Ads TBM Endeksi](https://212medya.com.tr/google-ads-tbm-endeksi/) (Google Ads Keyword Planner, Turkey, Turkish; fixed 8-keyword basket per sector). CPC only; no ROAS or CPL estimates.
- **Attribution & URL Tracking Hygiene:** Sanitizes marketing URLs by stripping sensitive parameters and PII (emails, telephone numbers, TCKN, credit cards) while strictly preserving critical advertising identifiers (`gclid`, `gbraid`, `wbraid`, `gad_source`, `fbclid`, `msclkid`, `ttclid`).
- **Zero External Dependencies:** Built entirely with standard Go libraries for maximum speed, security, and minimal binary footprint.

---

## Installation

```bash
go get -u github.com/fsakbas/roascalc
```

---

## Quickstart

### 1. Break-Even ROAS & Target CPA Calculation

```go
package main

import (
	"fmt"
	"github.com/fsakbas/roascalc"
)

func main() {
	// Calculate Break-Even ROAS for an e-commerce business with 25% gross margin
	beROAS, err := roascalc.BreakEvenROAS(0.25)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Break-Even ROAS: %.2fx (%.0f%%)\n", beROAS, beROAS*100)
	// Output: Break-Even ROAS: 4.00x (400%)

	// Calculate Target CPA: 1,500 TRY AOV, 40% Gross Margin, 15% Desired Net Margin
	maxCPA, err := roascalc.TargetCPA(1500.0, 0.40, 0.15)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Maximum Allowable CPA: %.2f TRY\n", maxCPA)
	// Output: Maximum Allowable CPA: 375.00 TRY
}
```

### 2. Google Ads Quality Score & Auction Dynamics

In Google Ads auctions, ad quality affects the price paid per click. Google does not publish a Quality Score to CPC table; the multipliers in this package are an illustrative model of that relationship, not measured values.

```go
package main

import (
	"fmt"
	"github.com/fsakbas/roascalc"
)

func main() {
	// Calculate effective CPC for a 50.0 TRY baseline bid
	cpcHighQS, _ := roascalc.EffectiveCPC(50.0, 10) // QS 10: -50% discount
	cpcLowQS, _ := roascalc.EffectiveCPC(50.0, 2)   // QS 2: +150% penalty

	fmt.Printf("Effective CPC with QS 10: %.2f TRY\n", cpcHighQS) // 25.00 TRY
	fmt.Printf("Effective CPC with QS 2:  %.2f TRY\n", cpcLowQS)  // 125.00 TRY

	// Simulate a Second-Price Ad Rank Auction
	bidders := []roascalc.Bidder{
		{ID: "HighQuality_Advertiser", MaxCPC: 30.0, QualityScore: 10, FormatImpact: 10.0},
		{ID: "LowQuality_Competitor", MaxCPC: 50.0, QualityScore: 4, FormatImpact: 5.0},
	}

	results, _ := roascalc.RunAuction(bidders, 10.0)
	winner := results[0]
	fmt.Printf("Auction Winner: %s (Paid CPC: %.2f TRY, Savings: %.1f%%)\n",
		winner.BidderID, winner.ActualCPC, winner.SavingsPct)
}
```

### 3. Comparing Your CPC with Turkish Sector Benchmarks

`roascalc` embeds 20 sectors from the Türkiye Google Ads TBM Endeksi (2026-12). The comparison places your actual CPC against the sector's Keyword Planner top-of-page bid range.

```go
package main

import (
	"fmt"
	"github.com/fsakbas/roascalc"
)

func main() {
	r, err := roascalc.CompareWithBenchmark("dis-klinigi", 55.0)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s: your CPC %.2f TRY, sector median %.2f TRY (%+.1f%%), top-of-page range %.2f–%.2f TRY → %s\n",
		r.SectorName, r.ActualCPC, r.MedianCPC, r.DiffFromMedianPct, r.TopOfPageBidLow, r.TopOfPageBidHigh, r.Position)
}
```

### 4. URL Sanitization & Privacy-Safe Attribution

Modern tracking compliance requires scrubbing PII while strictly retaining ad attribution parameters. On platforms like Google Ads Enhanced Conversions and **[Meta Reklam Ajansı](https://212medya.com.tr/hizmetler/facebook-reklam-verme/)** Server-Side CAPI setups, leaking plain-text user identifiers in URL strings leads to privacy penalties, whereas stripping `gclid` or `fbclid` destroys attribution data.

Furthermore, technical SEO teams at **[Kurumsal SEO Ajansı](https://212medya.com.tr/hizmetler/seo-ajansi/)** and **[SEO Ajansı](https://212medya.com.tr/hizmetler/seo-ajansi/)** rely on normalized, canonical query strings to eliminate crawl-budget waste and duplicate content issues.

```go
package main

import (
	"fmt"
	"github.com/fsakbas/roascalc"
)

func main() {
	dirtyURL := "https://212medya.com.tr/hizmetler/google-reklam-ajansi/?utm_source=google&utm_medium=cpc&gclid=CjwKCAiA_&email=customer%40example.com&phone=05321234567&password=secret"

	report, err := roascalc.SanitizeURL(dirtyURL)
	if err != nil {
		panic(err)
	}

	fmt.Println("Sanitized URL:", report.SanitizedURL)
	// Output: https://212medya.com.tr/hizmetler/google-reklam-ajansi/?gclid=CjwKCAiA_&utm_medium=cpc&utm_source=google
	// (email, phone, and password scrubbed; tracking IDs preserved)
}
```

---

## Turkish Google Ads CPC Benchmarks (2026-12)

Source: [Türkiye Google Ads TBM Endeksi](https://212medya.com.tr/google-ads-tbm-endeksi/) by 212 Medya, CC BY 4.0. Google Ads Keyword Planner historical metrics, Turkey, Turkish, Google Search; 8 fixed commercial keywords per sector. Average CPC is search-volume weighted. TRY, excluding VAT. Keyword Planner values are estimates.

| Sector ID | Sector | Avg CPC | Median CPC | Top-of-page bid | Monthly searches | YoY searches |
|---|---|---|---|---|---|---|
| `egitim-kurs` | Eğitim ve Kurslar | 344.32 | 84.40 | 49.06 – 488.46 | 65,660 | +18.6% |
| `dijital-ajans` | Dijital Pazarlama Hizmetleri | 256.75 | 327.84 | 72.13 – 952.25 | 46,380 | -19% |
| `nakliyat` | Nakliyat ve Lojistik | 218.64 | 175.15 | 61.44 – 262.62 | 167,920 | +4% |
| `yazilim-b2b` | B2B Yazılım ve SaaS | 156.81 | 268.36 | 27.80 – 218.45 | 87,330 | -20.1% |
| `temizlik-ev-hizmetleri` | Temizlik ve Ev Hizmetleri | 104.61 | 106.91 | 30.63 – 118.90 | 268,500 | +2.3% |
| `estetik-sac-ekimi` | Estetik, Saç Ekimi ve Medikal Güzellik | 83.85 | 77.62 | 18.63 – 104.65 | 143,600 | -10.7% |
| `isg-belgelendirme` | İSG (OSGB) ve Belgelendirme | 70.00 | 85.35 | 19.07 – 83.57 | 35,680 | -19.8% |
| `oto-servis` | Oto Servis ve Bakım | 68.22 | 36.76 | 30.56 – 129.43 | 116,480 | +11.5% |
| `psikolog-diyetisyen` | Psikolog ve Diyetisyen | 66.24 | 66.79 | 19.31 – 78.59 | 124,900 | -12.6% |
| `sigorta-finans` | Sigorta ve Finans | 61.12 | 74.81 | 19.41 – 57.31 | 646,100 | -25.3% |
| `dis-klinigi` | Diş Klinikleri | 43.33 | 41.66 | 15.76 – 90.43 | 177,800 | +0.6% |
| `yangin-guvenlik` | Yangın ve Güvenlik Ekipmanları | 39.40 | 50.47 | 10.03 – 80.25 | 87,800 | -21.4% |
| `organizasyon` | Düğün ve Organizasyon | 28.25 | 27.88 | 9.76 – 44.65 | 114,800 | -10% |
| `turizm-otel` | Turizm ve Konaklama | 24.37 | 21.51 | 8.39 – 28.93 | 809,200 | +1% |
| `spor-salonu` | Spor Salonu ve Pilates | 22.95 | 23.11 | 13.08 – 57.45 | 440,800 | +5.3% |
| `kuafor-guzellik` | Kuaför ve Güzellik Salonları | 21.92 | 24.20 | 11.06 – 47.13 | 436,600 | +6.5% |
| `veteriner-pet` | Veteriner ve Evcil Hayvan | 19.20 | 22.88 | 7.46 – 26.90 | 523,700 | -0.1% |
| `insaat-tadilat` | İnşaat, Tadilat ve İç Mimarlık | 18.19 | 43.98 | 4.80 – 26.26 | 208,480 | -21.9% |
| `e-ticaret` | E-ticaret ve Perakende | 12.91 | 10.11 | 3.72 – 14.74 | 339,200 | -12.2% |
| `emlak` | Emlak ve Konut Projeleri | 6.94 | 13.30 | 1.47 – 11.17 | 180,390 | -14.4% |

---

## Mathematical Formulations

### Return On Ad Spend (ROAS)
$$\text{ROAS} = \frac{\text{Revenue}}{\text{Ad Spend}}$$

### Break-Even ROAS
$$\text{Break-Even ROAS} = \frac{1}{\text{Gross Margin}} = \frac{\text{Revenue}}{\text{Revenue} - \text{COGS}}$$

### Profit On Ad Spend (POAS)
$$\text{POAS} = \frac{\text{Revenue} - \text{COGS}}{\text{Ad Spend}}$$

### Google Ads Actual CPC (Second-Price Auction)
$$\text{Actual CPC} = \frac{\text{Ad Rank}_{\text{Below}}}{\text{Quality Score}_{\text{Current}}} + 0.01$$

---

## Companion Packages

In addition to this native Go package, `roascalc` artifacts are released for:
- **npm / Node.js:** Companion package `roascalc` available in GitHub Releases as `.tgz`
- **PyPI / Python:** Companion package `roascalc` available in GitHub Releases as `.whl` and `.tar.gz`

---

## License

MIT License. Copyright (c) 2026 [212 Medya](https://212medya.com.tr) / Fatih Sakbaş.
See [LICENSE](LICENSE) for details.

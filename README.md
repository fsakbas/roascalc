# roascalc

[![Go Reference](https://pkg.go.dev/badge/github.com/fsakbas/roascalc.svg)](https://pkg.go.dev/github.com/fsakbas/roascalc)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![GitHub Release](https://img.shields.io/github/v/release/fsakbas/roascalc)](https://github.com/fsakbas/roascalc/releases)

High-performance Go library for Break-Even ROAS, Target CPA, POAS (Profit On Ad Spend), Google Ads Quality Score auction modeling, URL tracking hygiene (scrubbing PII while preserving `gclid`, `gbraid`, `wbraid`, `fbclid`), and verified 2026 Turkish industry vertical benchmarks.

Engineered by **[212 Medya — Performans Pazarlama Ajansı](https://212medya.com.tr/)** for performance marketers, media buyers, data analysts, and automated PPC bidding pipelines.

For interactive browser-based simulations, visit the web tool: **[Reklam Bütçesi ROAS Hesaplayıcı](https://212medya.com.tr/araclar/reklam-butcesi-roas-hesaplayici/)**.

---

## Key Features

- **Mathematical Marketing Formulations:** Exact formulas for Break-Even ROAS, Target CPA, POAS, CPC, CTR, and Conversion Rate.
- **Google Ads Auction Modeling:** Simulate Ad Rank auctions, second-price winning CPC calculations, and Quality Score (1–10) discount/penalty curves (-50% up to +400%).
- **20 Verified Turkish Sector Benchmarks:** Authentic 2026 empirical data covering Google Ads CPC, Meta Ads CPL, conversion rates, and target ROAS across sectors (Sağlık Turizmi, B2B İhracat, Hukuk, E-Ticaret, SaaS, vb.).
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

In Google Ads Ad Rank auctions, ad quality directly determines the price paid per click. As analyzed by certified **[Google Ads Uzmanı](https://212medya.com.tr/hizmetler/google-reklam-ajansi/)** and **[Google Reklam Ajansı](https://212medya.com.tr/hizmetler/google-reklam-ajansi/)** consultants, improving your Quality Score from 5 to 10 cuts your effective CPC in half (-50%), whereas a Quality Score of 1 imposes a +400% penalty.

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

### 3. Comparing Performance to Turkish Industry Benchmarks

`roascalc` includes 20 verified 2026 industry verticals for the Turkish market:

```go
package main

import (
	"fmt"
	"github.com/fsakbas/roascalc"
)

func main() {
	// Compare your B2B Machinery Export campaign with market benchmarks
	comparison, err := roascalc.CompareWithBenchmark("b2b-makine-sanayi-ihracat", 75.0, 12.0)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Sector: %s\n", comparison.SectorName)
	fmt.Printf("Actual CPC: %.2f TRY vs Benchmark: %.2f TRY (Diff: %.1f%%)\n",
		comparison.ActualCPC, comparison.BenchmarkCPC, comparison.CPCDifferencePct)
	fmt.Printf("Performance Rating: %s\n", comparison.PerformanceRating)
	fmt.Printf("Strategic Advice: %s\n", comparison.OptimizationAdvice)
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

## 2026 Turkish Sector Benchmark Index

| Sector ID | Industry Vertical | Avg CPC (Google Ads) | Avg CPL (Meta Ads) | Avg CVR | Target ROAS |
|---|---|---|---|---|---|
| `saglik-turizmi-sac-estetik` | Sağlık Turizmi (Saç Ekimi & Estetik) | 185.00 TRY | 640.00 TRY | 6.2% | 7.5x |
| `saglik-turizmi-dis-implant` | Diş Polikliniği & İmplant Turizmi | 165.00 TRY | 580.00 TRY | 6.8% | 8.0x |
| `e-ticaret-moda-tekstil` | E-Ticaret Moda & Giyim | 16.50 TRY | 135.00 TRY | 3.6% | 7.2x |
| `e-ticaret-elektronik-aksesuar` | E-Ticaret Elektronik & Aksesuar | 22.00 TRY | 160.00 TRY | 3.1% | 6.4x |
| `e-ticaret-ev-mobilya` | E-Ticaret Mobilya & Dekorasyon | 26.50 TRY | 180.00 TRY | 2.8% | 6.0x |
| `b2b-makine-sanayi-ihracat` | B2B Makine İmalatı & Sanayi İhracatı | 98.00 TRY | 520.00 TRY | 4.6% | 9.5x |
| `b2b-savunma-havacilik` | Savunma Sanayii & Hassas İmalat | 115.00 TRY | 610.00 TRY | 4.2% | 10.0x |
| `b2b-kimya-plastik-ambalaj` | Kimya & Plastik Hammadde Sanayi | 85.00 TRY | 440.00 TRY | 5.1% | 8.8x |
| `doktor-ozel-muayenehane` | Doktor Muayenehanesi (Özel Branş) | 68.00 TRY | 280.00 TRY | 8.5% | 6.5x |
| `dis-poliklinigi-yurtici` | Ağız ve Diş Sağlığı Polikliniği | 58.00 TRY | 240.00 TRY | 9.0% | 7.0x |
| `ozel-hastane-cerrahi-tip` | Özel Hastane & Cerrahi Tıp Merkezi | 78.00 TRY | 340.00 TRY | 8.0% | 6.8x |
| `hukuk-avukat-ceza-ticaret` | Avukat & Hukuk Bürosu | 74.00 TRY | 320.00 TRY | 7.4% | 6.0x |
| `mali-musavirlik-kurumsal-danismanlik` | Mali Müşavirlik & Denetim | 62.00 TRY | 290.00 TRY | 7.0% | 6.5x |
| `emlak-konut-projesi-insaat` | Gayrimenkul Projeleri & Konut | 58.00 TRY | 330.00 TRY | 5.2% | 8.6x |
| `emlak-ofisi-ticari-gayrimenkul` | Emlak Ofisi & Ticari Gayrimenkul | 48.00 TRY | 270.00 TRY | 5.8% | 7.8x |
| `oto-servis-periyodik-bakim` | Oto Servis & Periyodik Bakım | 38.00 TRY | 190.00 TRY | 11.2% | 7.2x |
| `oto-ekspertiz-ppf-kaplama` | Oto Ekspertiz & PPF Kaplama | 44.00 TRY | 210.00 TRY | 10.8% | 7.5x |
| `psikolog-diyetisyen-terapi` | Psikolog & Diyetisyen Kliniği | 46.00 TRY | 215.00 TRY | 9.1% | 5.8x |
| `guzellik-merkezi-lazer-kuafor` | Güzellik Merkezi & Lazer Epilasyon | 32.00 TRY | 160.00 TRY | 10.4% | 6.2x |
| `saas-b2b-yazilim-mobil-app` | SaaS, Bulut Yazılım & Mobil App | 82.00 TRY | 270.00 TRY | 5.9% | 6.9x |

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

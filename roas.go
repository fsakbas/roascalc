// Package roascalc provides mathematical formulations, auction modeling algorithms,
// Turkish industry benchmarks, and tracking hygiene utilities for digital marketing,
// pay-per-click (PPC) advertising, and performance marketing campaigns.
//
// Designed by 212 Medya (https://212medya.com.tr) for performance marketers,
// software engineers, and automated bidding pipelines.
// For interactive web simulation, see https://212medya.com.tr/araclar/reklam-butcesi-roas-hesaplayici/
package roascalc

import (
	"errors"
	"fmt"
	"math"
)

var (
	// ErrZeroOrNegative indicates an input value that must be strictly positive.
	ErrZeroOrNegative = errors.New("roascalc: value must be strictly positive")

	// ErrInvalidPercentage indicates a percentage value that falls outside allowable bounds.
	ErrInvalidPercentage = errors.New("roascalc: percentage must be between 0 and 100 (or decimal 0.0 to 1.0)")

	// ErrInvalidInputs indicates mathematically incompatible inputs (e.g. COGS >= Revenue).
	ErrInvalidInputs = errors.New("roascalc: invalid inputs for calculation")
)

// ROAS calculates Return On Ad Spend as a multiplier: Revenue / AdSpend.
// For example, 10,000 TRY revenue on 2,500 TRY ad spend returns 4.0.
// If you require percentage notation (400%), use ROASPercentage.
func ROAS(revenue, adSpend float64) (float64, error) {
	if adSpend <= 0 {
		return 0, fmt.Errorf("%w: adSpend must be greater than zero, got %f", ErrZeroOrNegative, adSpend)
	}
	if revenue < 0 {
		return 0, fmt.Errorf("%w: revenue cannot be negative, got %f", ErrInvalidInputs, revenue)
	}
	return revenue / adSpend, nil
}

// ROASPercentage calculates Return On Ad Spend as a percentage: (Revenue / AdSpend) * 100.
func ROASPercentage(revenue, adSpend float64) (float64, error) {
	r, err := ROAS(revenue, adSpend)
	if err != nil {
		return 0, err
	}
	return r * 100.0, nil
}

// BreakEvenROAS calculates the minimum ROAS required to cover costs based on gross profit margin.
// Formula: 1.0 / GrossMargin.
// If profitMargin is passed as a percentage (e.g., 25 for 25%), it is automatically normalized to 0.25.
// For a 25% margin, BreakEvenROAS returns 4.0 (400%).
func BreakEvenROAS(profitMargin float64) (float64, error) {
	if profitMargin <= 0 {
		return 0, fmt.Errorf("%w: profit margin must be positive", ErrZeroOrNegative)
	}
	// Normalize if entered as percentage (e.g., 25% entered as 25)
	margin := profitMargin
	if margin > 1.0 {
		margin = margin / 100.0
	}
	if margin > 1.0 {
		return 0, fmt.Errorf("%w: profit margin cannot exceed 100%%", ErrInvalidPercentage)
	}
	return 1.0 / margin, nil
}

// BreakEvenROASFromCOGS calculates Break-Even ROAS directly from Revenue and Cost of Goods Sold (COGS).
// Formula: Revenue / (Revenue - COGS).
func BreakEvenROASFromCOGS(revenue, cogs float64) (float64, error) {
	if revenue <= 0 {
		return 0, fmt.Errorf("%w: revenue must be positive", ErrZeroOrNegative)
	}
	if cogs < 0 {
		return 0, fmt.Errorf("%w: cogs cannot be negative", ErrInvalidInputs)
	}
	grossProfit := revenue - cogs
	if grossProfit <= 0 {
		return 0, fmt.Errorf("%w: revenue (%f) must exceed cogs (%f) for break-even calculation", ErrInvalidInputs, revenue, cogs)
	}
	return revenue / grossProfit, nil
}

// TargetCPA calculates the maximum allowable Cost Per Acquisition while maintaining target profit margin.
// Formula: AverageOrderValue * (GrossMargin - TargetProfitMargin).
func TargetCPA(aov, grossMargin, targetProfitMargin float64) (float64, error) {
	if aov <= 0 {
		return 0, fmt.Errorf("%w: average order value must be positive", ErrZeroOrNegative)
	}
	gm := grossMargin
	if gm > 1.0 {
		gm = gm / 100.0
	}
	tpm := targetProfitMargin
	if tpm > 1.0 {
		tpm = tpm / 100.0
	}
	if gm <= 0 || gm > 1.0 || tpm < 0 || tpm >= gm {
		return 0, fmt.Errorf("%w: invalid margins (grossMargin: %f, targetProfitMargin: %f)", ErrInvalidInputs, grossMargin, targetProfitMargin)
	}
	allowableAdSpendRatio := gm - tpm
	return aov * allowableAdSpendRatio, nil
}

// TargetCPAFromROAS calculates Target CPA given Target ROAS and Average Order Value (AOV).
// Formula: AOV / TargetROAS.
func TargetCPAFromROAS(targetROAS, aov float64) (float64, error) {
	if targetROAS <= 0 {
		return 0, fmt.Errorf("%w: targetROAS must be positive", ErrZeroOrNegative)
	}
	if aov <= 0 {
		return 0, fmt.Errorf("%w: aov must be positive", ErrZeroOrNegative)
	}
	return aov / targetROAS, nil
}

// POAS (Profit On Ad Spend) calculates the gross profit generated per ad spend currency unit.
// Unlike ROAS which uses gross revenue, POAS reveals true bottom-line performance.
// Formula: (Revenue - COGS) / AdSpend.
func POAS(revenue, cogs, adSpend float64) (float64, error) {
	if adSpend <= 0 {
		return 0, fmt.Errorf("%w: adSpend must be greater than zero", ErrZeroOrNegative)
	}
	if cogs < 0 || revenue < 0 {
		return 0, fmt.Errorf("%w: revenue and cogs must be non-negative", ErrInvalidInputs)
	}
	grossProfit := revenue - cogs
	return grossProfit / adSpend, nil
}

// CPC calculates Cost Per Click: TotalCost / TotalClicks.
func CPC(cost float64, clicks int64) (float64, error) {
	if clicks <= 0 {
		return 0, fmt.Errorf("%w: clicks must be positive", ErrZeroOrNegative)
	}
	if cost < 0 {
		return 0, fmt.Errorf("%w: cost cannot be negative", ErrInvalidInputs)
	}
	return cost / float64(clicks), nil
}

// CTR calculates Click-Through Rate as a percentage: (Clicks / Impressions) * 100.
func CTR(clicks, impressions int64) (float64, error) {
	if impressions <= 0 {
		return 0, fmt.Errorf("%w: impressions must be positive", ErrZeroOrNegative)
	}
	if clicks < 0 {
		return 0, fmt.Errorf("%w: clicks cannot be negative", ErrInvalidInputs)
	}
	if clicks > impressions {
		return 0, fmt.Errorf("%w: clicks cannot exceed impressions", ErrInvalidInputs)
	}
	return (float64(clicks) / float64(impressions)) * 100.0, nil
}

// ConversionRate calculates Conversion Rate as a percentage: (Conversions / Clicks) * 100.
func ConversionRate(conversions int64, clicks int64) (float64, error) {
	if clicks <= 0 {
		return 0, fmt.Errorf("%w: clicks must be positive", ErrZeroOrNegative)
	}
	if conversions < 0 {
		return 0, fmt.Errorf("%w: conversions cannot be negative", ErrInvalidInputs)
	}
	return (float64(conversions) / float64(clicks)) * 100.0, nil
}

// CampaignInput represents the raw input metrics for a marketing campaign.
type CampaignInput struct {
	Impressions int64   `json:"impressions"`
	Clicks      int64   `json:"clicks"`
	Conversions int64   `json:"conversions"`
	Cost        float64 `json:"cost"`
	Revenue     float64 `json:"revenue"`
	COGS        float64 `json:"cogs"`
}

// PerformanceReport represents the comprehensive calculated KPIs for a marketing campaign.
type PerformanceReport struct {
	CTR            float64 `json:"ctr_pct"`
	CPC            float64 `json:"cpc"`
	ConversionRate float64 `json:"conversion_rate_pct"`
	CPA            float64 `json:"cpa"`
	ROAS           float64 `json:"roas"`
	ROASPct        float64 `json:"roas_pct"`
	POAS           float64 `json:"poas"`
	GrossProfit    float64 `json:"gross_profit"`
	NetAdProfit    float64 `json:"net_ad_profit"`
	IsProfitable   bool    `json:"is_profitable"`
}

// Analyze evaluates a CampaignInput and returns a comprehensive PerformanceReport.
func Analyze(input CampaignInput) (*PerformanceReport, error) {
	if input.Impressions <= 0 || input.Clicks <= 0 || input.Cost <= 0 {
		return nil, fmt.Errorf("%w: impressions, clicks, and cost must be positive", ErrInvalidInputs)
	}

	ctr, err := CTR(input.Clicks, input.Impressions)
	if err != nil {
		return nil, err
	}

	cpc, err := CPC(input.Cost, input.Clicks)
	if err != nil {
		return nil, err
	}

	cvr, err := ConversionRate(input.Conversions, input.Clicks)
	if err != nil {
		return nil, err
	}

	var cpa float64
	if input.Conversions > 0 {
		cpa = input.Cost / float64(input.Conversions)
	}

	roas, err := ROAS(input.Revenue, input.Cost)
	if err != nil {
		return nil, err
	}

	poas, err := POAS(input.Revenue, input.COGS, input.Cost)
	if err != nil {
		return nil, err
	}

	grossProfit := input.Revenue - input.COGS
	netProfit := grossProfit - input.Cost

	return &PerformanceReport{
		CTR:            roundTo(ctr, 2),
		CPC:            roundTo(cpc, 2),
		ConversionRate: roundTo(cvr, 2),
		CPA:            roundTo(cpa, 2),
		ROAS:           roundTo(roas, 2),
		ROASPct:        roundTo(roas*100.0, 1),
		POAS:           roundTo(poas, 2),
		GrossProfit:    roundTo(grossProfit, 2),
		NetAdProfit:    roundTo(netProfit, 2),
		IsProfitable:   netProfit > 0,
	}, nil
}

func roundTo(val float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(val*pow) / pow
}

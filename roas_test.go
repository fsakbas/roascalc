package roascalc_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/fsakbas/roascalc"
)

func TestROAS(t *testing.T) {
	tests := []struct {
		name      string
		revenue   float64
		adSpend   float64
		wantROAS  float64
		wantError bool
	}{
		{"normal roas 4x", 10000, 2500, 4.0, false},
		{"break-even 1x", 5000, 5000, 1.0, false},
		{"sub 1x", 1000, 2000, 0.5, false},
		{"zero revenue", 0, 1000, 0.0, false},
		{"zero ad spend error", 5000, 0, 0.0, true},
		{"negative ad spend error", 5000, -100, 0.0, true},
		{"negative revenue error", -500, 1000, 0.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := roascalc.ROAS(tt.revenue, tt.adSpend)
			if (err != nil) != tt.wantError {
				t.Fatalf("ROAS() error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && math.Abs(got-tt.wantROAS) > 0.001 {
				t.Errorf("ROAS() = %v, want %v", got, tt.wantROAS)
			}
		})
	}
}

func TestROASPercentage(t *testing.T) {
	got, err := roascalc.ROASPercentage(10000, 2500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 400.0 {
		t.Errorf("expected 400.0, got %v", got)
	}

	_, err = roascalc.ROASPercentage(1000, 0)
	if err == nil {
		t.Errorf("expected error for zero ad spend")
	}
}

func TestBreakEvenROAS(t *testing.T) {
	tests := []struct {
		name      string
		margin    float64
		wantBE    float64
		wantError bool
	}{
		{"25% margin decimal", 0.25, 4.0, false},
		{"25% margin as percentage", 25.0, 4.0, false},
		{"50% margin", 0.50, 2.0, false},
		{"10% margin", 0.10, 10.0, false},
		{"100% margin", 1.0, 1.0, false},
		{"zero margin error", 0.0, 0.0, true},
		{"negative margin error", -0.10, 0.0, true},
		{"over 100% margin error", 150.0, 0.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := roascalc.BreakEvenROAS(tt.margin)
			if (err != nil) != tt.wantError {
				t.Fatalf("BreakEvenROAS() error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && math.Abs(got-tt.wantBE) > 0.001 {
				t.Errorf("BreakEvenROAS() = %v, want %v", got, tt.wantBE)
			}
		})
	}
}

func TestBreakEvenROASFromCOGS(t *testing.T) {
	// Revenue: 1000, COGS: 750 -> Profit: 250 (25% margin) -> BE ROAS: 4.0
	got, err := roascalc.BreakEvenROASFromCOGS(1000, 750)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(got-4.0) > 0.001 {
		t.Errorf("expected 4.0, got %v", got)
	}

	// Error: COGS >= Revenue
	_, err = roascalc.BreakEvenROASFromCOGS(1000, 1200)
	if err == nil {
		t.Errorf("expected error when COGS >= Revenue")
	}

	// Error: Negative revenue
	_, err = roascalc.BreakEvenROASFromCOGS(-100, 50)
	if err == nil {
		t.Errorf("expected error for negative revenue")
	}
}

func TestTargetCPA(t *testing.T) {
	// AOV: 1000 TL, Gross Margin: 40% (0.40), Target Profit: 15% (0.15)
	// Allowable ad spend per sale = 40% - 15% = 25% of 1000 = 250 TL
	got, err := roascalc.TargetCPA(1000, 0.40, 0.15)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(got-250.0) > 0.001 {
		t.Errorf("expected 250.0, got %v", got)
	}

	// Also test percentage format inputs: 40, 15
	gotPct, err := roascalc.TargetCPA(1000, 40, 15)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(gotPct-250.0) > 0.001 {
		t.Errorf("expected 250.0, got %v", gotPct)
	}

	// Error: invalid margins (target margin >= gross margin)
	_, err = roascalc.TargetCPA(1000, 0.20, 0.30)
	if err == nil {
		t.Errorf("expected error when target profit margin exceeds gross margin")
	}
}

func TestTargetCPAFromROAS(t *testing.T) {
	// Target ROAS: 5.0, AOV: 1000 TL -> Target CPA = 200 TL
	got, err := roascalc.TargetCPAFromROAS(5.0, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(got-200.0) > 0.001 {
		t.Errorf("expected 200.0, got %v", got)
	}

	_, err = roascalc.TargetCPAFromROAS(0, 1000)
	if err == nil {
		t.Errorf("expected error for zero targetROAS")
	}
}

func TestPOAS(t *testing.T) {
	// Revenue: 10000, COGS: 6000 -> Gross Profit: 4000. Ad Spend: 2000 -> POAS = 2.0
	got, err := roascalc.POAS(10000, 6000, 2000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(got-2.0) > 0.001 {
		t.Errorf("expected 2.0, got %v", got)
	}

	_, err = roascalc.POAS(10000, 6000, 0)
	if err == nil {
		t.Errorf("expected error for zero adSpend")
	}
}

func TestCPC_CTR_ConversionRate(t *testing.T) {
	cpc, err := roascalc.CPC(5000, 250)
	if err != nil || math.Abs(cpc-20.0) > 0.001 {
		t.Errorf("CPC expected 20.0, got %v (err: %v)", cpc, err)
	}

	ctr, err := roascalc.CTR(250, 10000)
	if err != nil || math.Abs(ctr-2.5) > 0.001 {
		t.Errorf("CTR expected 2.5%%, got %v (err: %v)", ctr, err)
	}

	cvr, err := roascalc.ConversionRate(25, 250)
	if err != nil || math.Abs(cvr-10.0) > 0.001 {
		t.Errorf("ConversionRate expected 10.0%%, got %v (err: %v)", cvr, err)
	}

	// Error cases
	if _, err := roascalc.CPC(100, 0); err == nil {
		t.Errorf("expected error for 0 clicks in CPC")
	}
	if _, err := roascalc.CTR(200, 100); err == nil {
		t.Errorf("expected error when clicks > impressions in CTR")
	}
	if _, err := roascalc.ConversionRate(10, 0); err == nil {
		t.Errorf("expected error for 0 clicks in ConversionRate")
	}
}

func TestAnalyze(t *testing.T) {
	input := roascalc.CampaignInput{
		Impressions: 50000,
		Clicks:      1500,
		Conversions: 90,
		Cost:        30000,
		Revenue:     180000,
		COGS:        90000,
	}

	report, err := roascalc.Analyze(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.CTR != 3.0 {
		t.Errorf("expected CTR 3.0, got %v", report.CTR)
	}
	if report.CPC != 20.0 {
		t.Errorf("expected CPC 20.0, got %v", report.CPC)
	}
	if report.ConversionRate != 6.0 {
		t.Errorf("expected CVR 6.0, got %v", report.ConversionRate)
	}
	if report.ROAS != 6.0 {
		t.Errorf("expected ROAS 6.0, got %v", report.ROAS)
	}
	if report.POAS != 3.0 {
		t.Errorf("expected POAS 3.0, got %v", report.POAS)
	}
	if !report.IsProfitable {
		t.Errorf("expected campaign to be profitable")
	}
}

// Godoc Examples
func ExampleROAS() {
	revenue := 50000.0 // TRY
	adSpend := 10000.0 // TRY

	roas, _ := roascalc.ROAS(revenue, adSpend)
	fmt.Printf("ROAS Multiplier: %.2fx\n", roas)
	// Output:
	// ROAS Multiplier: 5.00x
}

func ExampleBreakEvenROAS() {
	profitMargin := 0.25 // 25% gross profit margin

	beROAS, _ := roascalc.BreakEvenROAS(profitMargin)
	fmt.Printf("Break-Even ROAS: %.2fx (%.0f%%)\n", beROAS, beROAS*100)
	// Output:
	// Break-Even ROAS: 4.00x (400%)
}

func ExampleTargetCPA() {
	aov := 1500.0               // Average Order Value in TRY
	grossMargin := 0.40         // 40%
	targetProfitMargin := 0.15 // 15%

	maxCPA, _ := roascalc.TargetCPA(aov, grossMargin, targetProfitMargin)
	fmt.Printf("Maximum Allowable Target CPA: %.2f TRY\n", maxCPA)
	// Output:
	// Maximum Allowable Target CPA: 375.00 TRY
}

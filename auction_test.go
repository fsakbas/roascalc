package roascalc_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/fsakbas/roascalc"
)

func TestQualityScoreMultiplier(t *testing.T) {
	tests := []struct {
		qs             int
		wantMultiplier float64
		wantDiscount   float64
		wantError      bool
	}{
		{10, 0.500, -50.0, false},
		{9, 0.560, -44.0, false},
		{8, 0.625, -37.5, false},
		{7, 0.714, -28.6, false},
		{6, 0.833, -16.7, false},
		{5, 1.000, 0.0, false},
		{4, 1.250, 25.0, false},
		{3, 1.670, 67.0, false},
		{2, 2.500, 150.0, false},
		{1, 5.000, 400.0, false},
		{0, 0.0, 0.0, true},
		{11, 0.0, 0.0, true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("QS_%d", tt.qs), func(t *testing.T) {
			m, err := roascalc.QualityScoreMultiplier(tt.qs)
			if (err != nil) != tt.wantError {
				t.Fatalf("QualityScoreMultiplier() error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && math.Abs(m-tt.wantMultiplier) > 0.001 {
				t.Errorf("QualityScoreMultiplier() = %v, want %v", m, tt.wantMultiplier)
			}

			d, err := roascalc.QualityScoreDiscountPct(tt.qs)
			if (err != nil) != tt.wantError {
				t.Fatalf("QualityScoreDiscountPct() error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && math.Abs(d-tt.wantDiscount) > 0.001 {
				t.Errorf("QualityScoreDiscountPct() = %v, want %v", d, tt.wantDiscount)
			}
		})
	}
}

func TestEffectiveCPC(t *testing.T) {
	// Baseline CPC = 100 TRY
	// At QS 10 -> 50 TRY
	// At QS 1  -> 500 TRY
	cpc10, err := roascalc.EffectiveCPC(100.0, 10)
	if err != nil || math.Abs(cpc10-50.0) > 0.001 {
		t.Errorf("expected 50.0, got %v (err: %v)", cpc10, err)
	}

	cpc1, err := roascalc.EffectiveCPC(100.0, 1)
	if err != nil || math.Abs(cpc1-500.0) > 0.001 {
		t.Errorf("expected 500.0, got %v (err: %v)", cpc1, err)
	}

	_, err = roascalc.EffectiveCPC(0, 5)
	if err == nil {
		t.Errorf("expected error for zero reference CPC")
	}
}

func TestAdRank(t *testing.T) {
	// MaxCPC: 20, QS: 8, FormatImpact: 15 -> AdRank = (20 * 8) + 15 = 175
	rank, err := roascalc.AdRank(20.0, 8, 15.0)
	if err != nil || math.Abs(rank-175.0) > 0.001 {
		t.Errorf("expected 175.0, got %v (err: %v)", rank, err)
	}

	_, err = roascalc.AdRank(-5, 8, 0)
	if err == nil {
		t.Errorf("expected error for negative maxCPC")
	}

	_, err = roascalc.AdRank(10, 0, 0)
	if err == nil {
		t.Errorf("expected error for QS 0")
	}
}

func TestSecondPriceAuctionCPC(t *testing.T) {
	// AdRankBelow: 100, QS: 10 -> (100 / 10) + 0.01 = 10.01
	cpc, err := roascalc.SecondPriceAuctionCPC(100.0, 10)
	if err != nil || math.Abs(cpc-10.01) > 0.001 {
		t.Errorf("expected 10.01, got %v (err: %v)", cpc, err)
	}

	_, err = roascalc.SecondPriceAuctionCPC(-10, 5)
	if err == nil {
		t.Errorf("expected error for negative adRankBelow")
	}
}

func TestRunAuction(t *testing.T) {
	bidders := []roascalc.Bidder{
		{ID: "advertiser_A", MaxCPC: 25.0, QualityScore: 10, FormatImpact: 20.0}, // AdRank = 25*10 + 20 = 270
		{ID: "advertiser_B", MaxCPC: 35.0, QualityScore: 6, FormatImpact: 10.0},  // AdRank = 35*6 + 10 = 220
		{ID: "advertiser_C", MaxCPC: 45.0, QualityScore: 3, FormatImpact: 5.0},   // AdRank = 45*3 + 5 = 140
	}

	results, err := roascalc.RunAuction(bidders, 5.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	// Winner should be advertiser_A due to high QS
	if results[0].BidderID != "advertiser_A" {
		t.Errorf("expected winner advertiser_A, got %s", results[0].BidderID)
	}
	if results[0].Rank != 1 {
		t.Errorf("expected rank 1, got %d", results[0].Rank)
	}
	// Winner pays: (AdRank_B / QS_A) + 0.01 = (220 / 10) + 0.01 = 22.01 TRY
	if math.Abs(results[0].ActualCPC-22.01) > 0.01 {
		t.Errorf("expected actual CPC 22.01, got %v", results[0].ActualCPC)
	}
	// Winner had MaxCPC 25, pays 22.01, savings ~12%
	if results[0].SavingsPct <= 0 {
		t.Errorf("expected positive savings for winner")
	}

	// Empty bidders error
	_, err = roascalc.RunAuction(nil, 5.0)
	if err == nil {
		t.Errorf("expected error for empty bidders")
	}
}

func ExampleRunAuction() {
	bidders := []roascalc.Bidder{
		{ID: "Brand_HighQS", MaxCPC: 30.0, QualityScore: 10, FormatImpact: 10.0},
		{ID: "Competitor_LowQS", MaxCPC: 50.0, QualityScore: 4, FormatImpact: 5.0},
	}

	results, _ := roascalc.RunAuction(bidders, 10.0)
	winner := results[0]

	fmt.Printf("Winner: %s (Rank %d)\n", winner.BidderID, winner.Rank)
	fmt.Printf("Ad Rank: %.2f | Max Bid: %.2f TRY | Actual CPC Paid: %.2f TRY\n", winner.AdRank, winner.MaxCPC, winner.ActualCPC)
	// Output:
	// Winner: Brand_HighQS (Rank 1)
	// Ad Rank: 310.00 | Max Bid: 30.00 TRY | Actual CPC Paid: 20.51 TRY
}

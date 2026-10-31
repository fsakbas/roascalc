package roascalc_test

import (
	"fmt"
	"testing"

	"github.com/fsakbas/roascalc"
)

func TestBenchmarksListAndCount(t *testing.T) {
	bms := roascalc.ListBenchmarks()
	if len(bms) != 20 {
		t.Fatalf("expected exactly 20 sector benchmarks, got %d", len(bms))
	}

	ids := roascalc.BenchmarkIDs()
	if len(ids) != 20 {
		t.Fatalf("expected 20 IDs, got %d", len(ids))
	}

	for _, b := range bms {
		if b.ID == "" || b.Name == "" || b.GoogleAdsAvgCPCTRY <= 0 || b.TargetROAS <= 0 || b.ServiceURL == "" {
			t.Errorf("incomplete benchmark entry: %+v", b)
		}
	}
}

func TestGetBenchmark(t *testing.T) {
	// Exact match
	bm, err := roascalc.GetBenchmark("saglik-turizmi-sac-estetik")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bm.GoogleAdsAvgCPCTRY != 185.0 {
		t.Errorf("expected 185.0 CPC, got %v", bm.GoogleAdsAvgCPCTRY)
	}
	if bm.TargetROAS != 7.5 {
		t.Errorf("expected 7.5 Target ROAS, got %v", bm.TargetROAS)
	}

	// Case insensitivity & trim
	bmUpper, err := roascalc.GetBenchmark("  SAGLIK-TURIZMI-SAC-ESTETIK  ")
	if err != nil {
		t.Fatalf("unexpected error with uppercase: %v", err)
	}
	if bmUpper.ID != bm.ID {
		t.Errorf("mismatch in fetched ID")
	}

	// Not found error
	_, err = roascalc.GetBenchmark("non-existent-sector")
	if err == nil {
		t.Errorf("expected error for non-existent sector")
	}
}

func TestCompareWithBenchmark(t *testing.T) {
	// Sector: b2b-makine-sanayi-ihracat (Avg CPC: 98, Target ROAS: 9.5)
	// Actual: CPC: 70, ROAS: 12.0 -> Outperforming (EXCELLENT)
	res, err := roascalc.CompareWithBenchmark("b2b-makine-sanayi-ihracat", 70.0, 12.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.PerformanceRating != "EXCELLENT" {
		t.Errorf("expected EXCELLENT rating, got %s", res.PerformanceRating)
	}
	if res.CPCDifferencePct >= 0 {
		t.Errorf("expected negative CPC diff (cheaper than benchmark)")
	}

	// Healthy scenario (ROAS diff >= 0 but not meeting EXCELLENT)
	resHealthy, err := roascalc.CompareWithBenchmark("b2b-makine-sanayi-ihracat", 110.0, 10.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resHealthy.PerformanceRating != "HEALTHY" {
		t.Errorf("expected HEALTHY rating, got %s", resHealthy.PerformanceRating)
	}

	// Moderate scenario (ROAS diff between -20% and 0%)
	resModerate, err := roascalc.CompareWithBenchmark("b2b-makine-sanayi-ihracat", 100.0, 8.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resModerate.PerformanceRating != "MODERATE" {
		t.Errorf("expected MODERATE rating, got %s", resModerate.PerformanceRating)
	}

	// Underperforming scenario
	resLow, err := roascalc.CompareWithBenchmark("b2b-makine-sanayi-ihracat", 150.0, 5.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resLow.PerformanceRating != "CRITICAL_ATTENTION_NEEDED" {
		t.Errorf("expected CRITICAL_ATTENTION_NEEDED, got %s", resLow.PerformanceRating)
	}

	// Error input
	_, err = roascalc.CompareWithBenchmark("b2b-makine-sanayi-ihracat", -10, 5.0)
	if err == nil {
		t.Errorf("expected error for negative CPC")
	}
}

func ExampleGetBenchmark() {
	bm, _ := roascalc.GetBenchmark("saglik-turizmi-sac-estetik")
	fmt.Printf("Sector: %s\n", bm.Name)
	fmt.Printf("Benchmark CPC: %.2f TRY | Target ROAS: %.1fx\n", bm.GoogleAdsAvgCPCTRY, bm.TargetROAS)
	// Output:
	// Sector: Sağlık Turizmi (Saç Ekimi & Estetik — UK/DE/GCC)
	// Benchmark CPC: 185.00 TRY | Target ROAS: 7.5x
}

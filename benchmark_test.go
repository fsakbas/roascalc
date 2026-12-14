package roascalc_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/fsakbas/roascalc"
)

func TestBenchmarksListAndCount(t *testing.T) {
	bms := roascalc.ListBenchmarks()
	if len(bms) != 20 {
		t.Fatalf("expected 20 benchmarks, got %d", len(bms))
	}
	if len(roascalc.BenchmarkIDs()) != len(bms) {
		t.Fatal("BenchmarkIDs length mismatch")
	}
	for _, b := range bms {
		if b.AvgCPCTRY <= 0 || b.MedianCPCTRY <= 0 || b.TopOfPageBidHighTRY < b.TopOfPageBidLowTRY {
			t.Errorf("invalid benchmark %+v", b)
		}
	}
}

func TestGetBenchmark(t *testing.T) {
	bm, err := roascalc.GetBenchmark("  E-TICARET ")
	if err != nil {
		t.Fatal(err)
	}
	if bm.ID != "e-ticaret" {
		t.Fatalf("got %q", bm.ID)
	}
	if _, err := roascalc.GetBenchmark("yok"); !errors.Is(err, roascalc.ErrSectorNotFound) {
		t.Fatalf("expected ErrSectorNotFound, got %v", err)
	}
}

func TestCompareWithBenchmark(t *testing.T) {
	bm, _ := roascalc.GetBenchmark("e-ticaret")
	cases := []struct {
		cpc  float64
		want string
	}{
		{bm.TopOfPageBidLowTRY / 2, "BELOW_RANGE"},
		{(bm.TopOfPageBidLowTRY + bm.TopOfPageBidHighTRY) / 2, "IN_RANGE"},
		{bm.TopOfPageBidHighTRY * 2, "ABOVE_RANGE"},
	}
	for _, c := range cases {
		r, err := roascalc.CompareWithBenchmark("e-ticaret", c.cpc)
		if err != nil {
			t.Fatal(err)
		}
		if r.Position != c.want {
			t.Errorf("cpc %.2f: got %s want %s", c.cpc, r.Position, c.want)
		}
	}
	if _, err := roascalc.CompareWithBenchmark("e-ticaret", 0); err == nil {
		t.Fatal("expected error for zero CPC")
	}
}

func ExampleGetBenchmark() {
	bm, _ := roascalc.GetBenchmark("e-ticaret")
	fmt.Printf("%s median CPC: %.2f TRY (%s)\n", bm.Name, bm.MedianCPCTRY, roascalc.BenchmarkPeriod)
	// Output:
	// E-ticaret ve Perakende median CPC: 10.11 TRY (2026-12)
}

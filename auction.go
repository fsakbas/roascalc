// Package roascalc Google Ads Auction Modeling.
//
// In Google Ads auctions, your actual Cost Per Click (CPC) is governed by
// Quality Score (1 to 10) and Ad Rank dynamics. High Quality Score delivers
// up to a 50% discount on CPC, whereas poor Quality Score penalizes bids by up to +400%.
//
// For in-depth audit and campaign optimization methodologies, see 212 Medya's
// Google Ads Agency guide: https://212medya.com.tr/hizmetler/google-reklam-ajansi/
package roascalc

import (
	"errors"
	"fmt"
	"sort"
)

var (
	// ErrInvalidQualityScore indicates a Quality Score outside the valid 1-10 range.
	ErrInvalidQualityScore = errors.New("roascalc: Quality Score must be an integer between 1 and 10")

	// ErrNoBidders indicates an empty list of auction participants.
	ErrNoBidders = errors.New("roascalc: auction requires at least one bidder")
)

// qsMultipliers maps Quality Score (1..10) to effective CPC multiplier relative to baseline QS 5.
// Derived from industry empirical data documented by Google Ads benchmarks.
var qsMultipliers = map[int]float64{
	10: 0.500, // -50.0% discount
	9:  0.560, // -44.0% discount
	8:  0.625, // -37.5% discount
	7:  0.714, // -28.6% discount
	6:  0.833, // -16.7% discount
	5:  1.000, // Baseline (0.0% change)
	4:  1.250, // +25.0% penalty
	3:  1.670, // +67.0% penalty
	2:  2.500, // +150.0% penalty
	1:  5.000, // +400.0% penalty
}

// qsDiscounts maps Quality Score (1..10) to percentage change vs baseline QS 5.
var qsDiscounts = map[int]float64{
	10: -50.0,
	9:  -44.0,
	8:  -37.5,
	7:  -28.6,
	6:  -16.7,
	5:  0.0,
	4:  25.0,
	3:  67.0,
	2:  150.0,
	1:  400.0,
}

// QualityScoreMultiplier returns the CPC multiplier for a given Quality Score (1-10).
// QS 10 returns 0.50 (-50%), QS 5 returns 1.0 (baseline), QS 1 returns 5.0 (+400%).
func QualityScoreMultiplier(qs int) (float64, error) {
	if qs < 1 || qs > 10 {
		return 0, fmt.Errorf("%w: got %d", ErrInvalidQualityScore, qs)
	}
	return qsMultipliers[qs], nil
}

// QualityScoreDiscountPct returns the percentage change in CPC relative to baseline QS 5.
// A negative return indicates a discount (e.g. -50.0 for QS 10); positive indicates a penalty.
func QualityScoreDiscountPct(qs int) (float64, error) {
	if qs < 1 || qs > 10 {
		return 0, fmt.Errorf("%w: got %d", ErrInvalidQualityScore, qs)
	}
	return qsDiscounts[qs], nil
}

// EffectiveCPC calculates the actual expected CPC given a baseline reference CPC (at QS 5)
// and the current ad's Quality Score.
func EffectiveCPC(referenceCPC float64, qs int) (float64, error) {
	if referenceCPC <= 0 {
		return 0, fmt.Errorf("%w: reference CPC must be positive", ErrZeroOrNegative)
	}
	multiplier, err := QualityScoreMultiplier(qs)
	if err != nil {
		return 0, err
	}
	return referenceCPC * multiplier, nil
}

// AdRank calculates Google Ads Ad Rank: MaxCPC * QualityScore + FormatImpact.
// FormatImpact accounts for assets/extensions, ad formats, and expected CTR improvements.
func AdRank(maxCPC float64, qualityScore int, formatImpact float64) (float64, error) {
	if maxCPC <= 0 {
		return 0, fmt.Errorf("%w: maxCPC must be positive", ErrZeroOrNegative)
	}
	if qualityScore < 1 || qualityScore > 10 {
		return 0, fmt.Errorf("%w: got %d", ErrInvalidQualityScore, qualityScore)
	}
	return (maxCPC * float64(qualityScore)) + formatImpact, nil
}

// SecondPriceAuctionCPC calculates the minimum actual CPC required to beat the competitor
// directly below in Ad Rank.
// Standard Google Second-Price Auction formula: (AdRank_Below / QualityScore_Current) + 0.01.
func SecondPriceAuctionCPC(adRankBelow float64, qualityScoreCurrent int) (float64, error) {
	if qualityScoreCurrent < 1 || qualityScoreCurrent > 10 {
		return 0, fmt.Errorf("%w: got %d", ErrInvalidQualityScore, qualityScoreCurrent)
	}
	if adRankBelow < 0 {
		return 0, fmt.Errorf("%w: adRankBelow cannot be negative", ErrInvalidInputs)
	}
	cpc := (adRankBelow / float64(qualityScoreCurrent)) + 0.01
	return roundTo(cpc, 2), nil
}

// Bidder represents an advertiser competing in a simulated ad auction.
type Bidder struct {
	ID           string  `json:"id"`
	MaxCPC       float64 `json:"max_cpc"`
	QualityScore int     `json:"quality_score"`
	FormatImpact float64 `json:"format_impact"`
}

// AuctionResultEntry represents the final standing and pricing for an auction participant.
type AuctionResultEntry struct {
	Rank         int     `json:"rank"`
	BidderID     string  `json:"bidder_id"`
	AdRank       float64 `json:"ad_rank"`
	ActualCPC    float64 `json:"actual_cpc"`
	MaxCPC       float64 `json:"max_cpc"`
	QualityScore int     `json:"quality_score"`
	SavingsPct   float64 `json:"savings_pct"`
}

// RunAuction simulates a generalized second-price Ad Rank auction among competing bidders.
// Returns the ranked results sorted from highest Ad Rank (position 1) to lowest.
func RunAuction(bidders []Bidder, reservePrice float64) ([]AuctionResultEntry, error) {
	if len(bidders) == 0 {
		return nil, ErrNoBidders
	}

	type evaluatedBidder struct {
		bidder Bidder
		adRank float64
	}

	evaluated := make([]evaluatedBidder, 0, len(bidders))
	for _, b := range bidders {
		rank, err := AdRank(b.MaxCPC, b.QualityScore, b.FormatImpact)
		if err != nil {
			return nil, fmt.Errorf("bidder %s invalid: %w", b.ID, err)
		}
		evaluated = append(evaluated, evaluatedBidder{bidder: b, adRank: rank})
	}

	// Sort descending by AdRank
	sort.Slice(evaluated, func(i, j int) bool {
		return evaluated[i].adRank > evaluated[j].adRank
	})

	results := make([]AuctionResultEntry, len(evaluated))
	for i := 0; i < len(evaluated); i++ {
		current := evaluated[i]
		var actualCPC float64

		if i < len(evaluated)-1 {
			// Second-price rule against next competitor
			next := evaluated[i+1]
			calcCPC, err := SecondPriceAuctionCPC(next.adRank, current.bidder.QualityScore)
			if err != nil {
				return nil, err
			}
			actualCPC = calcCPC
		} else {
			// Lowest eligible bidder pays reserve price or minimum 0.01
			minCPC := reservePrice
			if minCPC < 0.01 {
				minCPC = 0.01
			}
			actualCPC = minCPC
		}

		// Cap at MaxCPC
		if actualCPC > current.bidder.MaxCPC {
			actualCPC = current.bidder.MaxCPC
		}

		savings := 0.0
		if current.bidder.MaxCPC > 0 {
			savings = ((current.bidder.MaxCPC - actualCPC) / current.bidder.MaxCPC) * 100.0
		}

		results[i] = AuctionResultEntry{
			Rank:         i + 1,
			BidderID:     current.bidder.ID,
			AdRank:       roundTo(current.adRank, 2),
			ActualCPC:    roundTo(actualCPC, 2),
			MaxCPC:       current.bidder.MaxCPC,
			QualityScore: current.bidder.QualityScore,
			SavingsPct:   roundTo(savings, 1),
		}
	}

	return results, nil
}

/**
 * roascalc - JavaScript/Node.js Companion Package
 * By 212 Medya (https://212medya.com.tr)
 */

const QS_MULTIPLIERS = {
  10: 0.50,
  9: 0.56,
  8: 0.625,
  7: 0.714,
  6: 0.833,
  5: 1.00,
  4: 1.25,
  3: 1.67,
  2: 2.50,
  1: 5.00,
};

function roas(revenue, adSpend) {
  if (adSpend <= 0) throw new Error("adSpend must be positive");
  return revenue / adSpend;
}

function breakEvenRoas(margin) {
  if (margin <= 0) throw new Error("margin must be positive");
  const m = margin > 1.0 ? margin / 100 : margin;
  return 1 / m;
}

function targetCpa(aov, grossMargin, targetProfitMargin) {
  const gm = grossMargin > 1 ? grossMargin / 100 : grossMargin;
  const tpm = targetProfitMargin > 1 ? targetProfitMargin / 100 : targetProfitMargin;
  if (gm <= 0 || tpm < 0 || tpm >= gm) throw new Error("invalid margins");
  return aov * (gm - tpm);
}

function poas(revenue, cogs, adSpend) {
  if (adSpend <= 0) throw new Error("adSpend must be positive");
  return (revenue - cogs) / adSpend;
}

function effectiveCpc(referenceCpc, qualityScore) {
  if (qualityScore < 1 || qualityScore > 10) throw new Error("Quality score must be 1-10");
  return referenceCpc * QS_MULTIPLIERS[qualityScore];
}

function adRank(maxCpc, qualityScore, formatImpact = 0) {
  return (maxCpc * qualityScore) + formatImpact;
}

function secondPriceAuctionCpc(adRankBelow, qualityScoreCurrent) {
  return (adRankBelow / qualityScoreCurrent) + 0.01;
}

module.exports = {
  roas,
  breakEvenRoas,
  targetCpa,
  poas,
  effectiveCpc,
  adRank,
  secondPriceAuctionCpc,
};

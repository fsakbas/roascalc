export function roas(revenue: number, adSpend: number): number;
export function breakEvenRoas(margin: number): number;
export function targetCpa(aov: number, grossMargin: number, targetProfitMargin: number): number;
export function poas(revenue: number, cogs: number, adSpend: number): number;
export function effectiveCpc(referenceCpc: number, qualityScore: number): number;
export function adRank(maxCpc: number, qualityScore: number, formatImpact?: number): number;
export function secondPriceAuctionCpc(adRankBelow: number, qualityScoreCurrent: number): number;

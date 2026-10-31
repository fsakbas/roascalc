"""
roascalc - Python Companion Package
Engineered by 212 Medya (https://212medya.com.tr)
"""

QS_MULTIPLIERS = {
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
}

def roas(revenue: float, ad_spend: float) -> float:
    if ad_spend <= 0:
        raise ValueError("ad_spend must be positive")
    return revenue / ad_spend

def break_even_roas(profit_margin: float) -> float:
    if profit_margin <= 0:
        raise ValueError("profit_margin must be positive")
    margin = profit_margin / 100.0 if profit_margin > 1.0 else profit_margin
    return 1.0 / margin

def target_cpa(aov: float, gross_margin: float, target_profit_margin: float) -> float:
    gm = gross_margin / 100.0 if gross_margin > 1.0 else gross_margin
    tpm = target_profit_margin / 100.0 if target_profit_margin > 1.0 else target_profit_margin
    if gm <= 0 or tpm < 0 or tpm >= gm:
        raise ValueError("invalid margins")
    return aov * (gm - tpm)

def poas(revenue: float, cogs: float, ad_spend: float) -> float:
    if ad_spend <= 0:
        raise ValueError("ad_spend must be positive")
    return (revenue - cogs) / ad_spend

def effective_cpc(reference_cpc: float, quality_score: int) -> float:
    if quality_score < 1 or quality_score > 10:
        raise ValueError("quality_score must be between 1 and 10")
    return reference_cpc * QS_MULTIPLIERS[quality_score]

def ad_rank(max_cpc: float, quality_score: int, format_impact: float = 0.0) -> float:
    return (max_cpc * quality_score) + format_impact

def second_price_cpc(ad_rank_below: float, quality_score_current: int) -> float:
    return round((ad_rank_below / quality_score_current) + 0.01, 2)

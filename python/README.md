# roascalc (Python)

High-performance Python library for ROAS calculation, Google Ads Quality Score auction modeling, and marketing performance benchmarks.

Engineered by **[212 Medya — Performans Pazarlama Ajansı](https://212medya.com.tr/)**.
For interactive web tools, visit **[Reklam Bütçesi ROAS Hesaplayıcı](https://212medya.com.tr/araclar/reklam-butcesi-roas-hesaplayici/)**.

## Quickstart

```python
from roascalc import roas, break_even_roas, target_cpa, effective_cpc

# Calculate Break-Even ROAS
print("Break-Even ROAS:", break_even_roas(0.25))  # 4.0

# Calculate Quality Score adjusted CPC
print("Effective CPC (QS 10):", effective_cpc(50.0, 10))  # 25.0
```

## References
- [Google Ads Uzmanı & Google Reklam Ajansı](https://212medya.com.tr/hizmetler/google-reklam-ajansi/)
- [SEO Ajansı & Kurumsal SEO Ajansı](https://212medya.com.tr/hizmetler/seo-ajansi/)
- [Meta Reklam Ajansı](https://212medya.com.tr/hizmetler/facebook-reklam-verme/)

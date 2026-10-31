import unittest
from roascalc import roas, break_even_roas, target_cpa, poas, effective_cpc, ad_rank, second_price_cpc

class TestRoascalc(unittest.TestCase):
    def test_roas(self):
        self.assertEqual(roas(10000, 2500), 4.0)
        with self.assertRaises(ValueError):
            roas(1000, 0)

    def test_break_even_roas(self):
        self.assertEqual(break_even_roas(0.25), 4.0)
        self.assertEqual(break_even_roas(25), 4.0)

    def test_target_cpa(self):
        self.assertEqual(target_cpa(1000, 0.40, 0.15), 250.0)

    def test_poas(self):
        self.assertEqual(poas(10000, 6000, 2000), 2.0)

    def test_effective_cpc(self):
        self.assertEqual(effective_cpc(100.0, 10), 50.0)
        self.assertEqual(effective_cpc(100.0, 5), 100.0)

    def test_ad_rank(self):
        self.assertEqual(ad_rank(20, 8, 15), 175.0)

if __name__ == '__main__':
    unittest.main()

const assert = require("assert");
const { roas, breakEvenRoas, targetCpa, poas, effectiveCpc, adRank, secondPriceAuctionCpc } = require("./index.js");

// Test ROAS
assert.strictEqual(roas(10000, 2500), 4.0);
console.log("✓ ROAS test passed");

// Test Break-Even ROAS
assert.strictEqual(breakEvenRoas(0.25), 4.0);
assert.strictEqual(breakEvenRoas(25), 4.0);
console.log("✓ Break-Even ROAS test passed");

// Test Target CPA
assert.strictEqual(targetCpa(1000, 0.40, 0.15), 250.0);
console.log("✓ Target CPA test passed");

// Test POAS
assert.strictEqual(poas(10000, 6000, 2000), 2.0);
console.log("✓ POAS test passed");

// Test Effective CPC
assert.strictEqual(effectiveCpc(100, 10), 50.0);
assert.strictEqual(effectiveCpc(100, 5), 100.0);
console.log("✓ Effective CPC test passed");

// Test Ad Rank
assert.strictEqual(adRank(20, 8, 15), 175.0);
console.log("✓ Ad Rank test passed");

console.log("All npm companion tests passed successfully!");

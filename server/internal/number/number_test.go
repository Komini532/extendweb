package number

import "testing"

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestProduct(t *testing.T) {
	// 118 × 200% × 祝福13個(7.5倍) × 装力4個(3倍) × 運2倍
	got := New(118).Mul(20000, BP).Mul(10000+5000*13, BP).Mul(10000+5000*4, BP).Mul(20000, BP).Floor()
	eq(t, got, 10620)
	eq(t, New(100).Mul(BP, 15000).Floor(), 66)                 // 切り捨て
	eq(t, New(1).Mul(15000, BP).Mul(15000, BP).Floor(), 2)     // 最後に一度だけ割る(2.25)。途中で割ると1になる
	eq(t, New(Max).Mul(20000, BP).Mul(BP, 20000).Floor(), Max) // 途中で int64 を超えても正確
	eq(t, New(Max).Mul(20000, BP).Floor(), Max)                // 上限に収める
	eq(t, New(-5).Floor(), 0)                                  // 下限に収める
}

func TestAdd(t *testing.T) {
	eq(t, Add(Max, 1), Max)
	eq(t, Add(Max, Max), Max)
	eq(t, Add(5, -9), 0)
	eq(t, Add(2, 3), 5)
}

func TestPortion(t *testing.T) {
	eq(t, Portion(11800, 1500), 1770)
	eq(t, Portion(99, 3000), 29)
	eq(t, Portion(Max, BP), Max)
}

func TestCompareRatioNearMax(t *testing.T) {
	eq(t, CompareRatio(Max/2, Max, 5000, BP), -1) // (Max-1)/2 は半分より僅かに小さい
	eq(t, CompareRatio(Max/2+1, Max, 5000, BP), 1)
	eq(t, CompareRatio(5900, 11800, 5000, BP), 0)
}

package battle

import "testing"

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func testRules() Rules {
	return Rules{
		StackBP: 5000, LuckBaseBP: 500, LuckStepBP: 500, LuckMulBP: 20000, RerunStepBP: 500, RerunMax: 16,
		Favorable: map[Kind]bool{AtkUp: true, DefUp: true, Charge: true, Luck: true, Rerun: true, Barrier: true},
	}
}

// script は決めた値を順に返す乱数。尽きたら panic する。
type script struct{ vals []int }

func (s *script) IntN(n int) int {
	if len(s.vals) == 0 {
		panic("想定より多く乱数を使った")
	}
	v := s.vals[0]
	s.vals = s.vals[1:]
	if v >= n {
		panic("乱数の範囲を超えた値")
	}
	return v
}

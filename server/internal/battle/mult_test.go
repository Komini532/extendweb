package battle

import "testing"

func TestDamage(t *testing.T) {
	b := func(k Kind, s Slot, n int) Buff { return Buff{Kind: k, Slot: s, Count: n} }
	cases := []struct {
		name string
		s    strike
		want int64
	}{
		{"素の一撃", strike{100, 10000, nil, nil, false}, 100},
		{"祝福4個で3倍", strike{100, 10000, []Buff{b("atk_up", "blessing", 4)}, nil, false}, 300},
		{"同じ枠は個数を足す", strike{100, 10000, []Buff{b("atk_up", "might", 1), b("atk_up", "might", 1)}, nil, false}, 200},
		{"3枠は掛け合わせる 3×2×1.5", strike{100, 10000, []Buff{b("atk_up", "blessing", 4), b("atk_up", "might", 2), b("atk_up", "gear", 1)}, nil, false}, 900},
		{"差し引き-1個は1/1.5", strike{100, 10000, []Buff{b("atk_up", "might", 1), b("atk_down", "might", 2)}, nil, false}, 66},
		{"相殺は枠の中だけ 1.5/1.5", strike{100, 10000, []Buff{b("atk_up", "blessing", 1), b("atk_down", "might", 1)}, nil, false}, 100},
		{"溜めは上昇と足す", strike{100, 10000, []Buff{b("atk_up", "might", 1), b("charge", "might", 3)}, nil, false}, 300},
		{"溜めは低下と相殺しない 2.5/1.5", strike{100, 10000, []Buff{b("atk_down", "might", 1), b("charge", "might", 3)}, nil, false}, 166},
		{"防御5個で1/3.5", strike{100, 10000, nil, []Buff{b("def_up", "might", 5)}, false}, 28},
		{"防御低下4個で3倍", strike{100, 10000, nil, []Buff{b("def_down", "might", 4)}, false}, 300},
		{"受ける側の溜めは働かない", strike{100, 10000, nil, []Buff{b("charge", "might", 3)}, false}, 100},
		{"運の一撃", strike{100, 8000, nil, nil, true}, 160},
		{"最低1", strike{1, 5000, nil, []Buff{b("def_up", "might", 9)}, false}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { eq(t, damage(testRules(), c.s), c.want) })
	}
}

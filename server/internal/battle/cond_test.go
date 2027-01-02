package battle

import "testing"

func TestHolds(t *testing.T) {
	cases := []struct {
		name string
		set  func(s *State)
		c    Cond
		want bool
	}{
		{"条件なし", nil, Cond{}, true},
		{"3の倍数", nil, Cond{TurnMod: 3, TurnRem: []int{0}}, true},
		{"3の倍数以外", nil, Cond{TurnMod: 3, TurnRem: []int{1, 2}}, false},
		{"3ターン目まで", nil, Cond{TurnMax: 3}, true},
		{"4ターン目は外れる", func(s *State) { s.Turn = 4 }, Cond{TurnMax: 3}, false},
		{"50%ちょうどは以上", func(s *State) { s.Sides[0].HP = 5000 }, Cond{HPMinBP: 5000}, true},
		{"50%に1足りない", func(s *State) { s.Sides[0].HP = 4999 }, Cond{HPMinBP: 5000}, false},
		{"50%ちょうどは以下", func(s *State) { s.Sides[0].HP = 5000 }, Cond{HPMaxBP: 5000}, true},
		{"1だけ超える", func(s *State) { s.Sides[0].HP = 5001 }, Cond{HPMaxBP: 5000}, false},
		{"自分のバフ", func(s *State) { s.Sides[0].Buffs = []Buff{{Kind: Charge, Slot: Might, Count: 3}} }, Cond{SelfHas: Charge}, true},
		{"自分にない", nil, Cond{SelfHas: Charge}, false},
		{"相手のバフ", func(s *State) { s.Sides[1].Buffs = []Buff{{Kind: DefDown, Slot: Might, Count: 1}} }, Cond{FoeHas: DefDown}, true},
		{"相手にある", func(s *State) { s.Sides[1].Buffs = []Buff{{Kind: DefDown, Slot: Might, Count: 1}} }, Cond{FoeLacks: DefDown}, false},
		{"相手にない", nil, Cond{FoeLacks: DefDown}, true},
		{"相手の不利なバフ", func(s *State) { s.Sides[1].Buffs = []Buff{{Kind: DefDown, Slot: Might, Count: 1}} }, Cond{FoeUnfavorable: true}, true},
		{"有利なバフは数えない", func(s *State) { s.Sides[1].Buffs = []Buff{{Kind: DefUp, Slot: Might, Count: 1}} }, Cond{FoeUnfavorable: true}, false},
		{"攻撃を受けた", func(s *State) { s.Sides[0].HitThisTurn = true }, Cond{HitThisTurn: true}, true},
		{"攻撃を受けていない", nil, Cond{HitThisTurn: true}, false},
		{"種類0は奇数でない", nil, Cond{BuffKindsOdd: true}, false},
		{"同じ名前は1種類", func(s *State) {
			s.Sides[0].Buffs = []Buff{{Kind: AtkUp, Slot: Blessing, Count: 1}, {Kind: AtkUp, Slot: Might, Count: 1}}
		}, Cond{BuffKindsOdd: true}, true},
		{"2種類", func(s *State) {
			s.Sides[0].Buffs = []Buff{{Kind: AtkUp, Slot: Blessing, Count: 1}, {Kind: Luck, Slot: Blessing, Count: 1}}
		}, Cond{BuffKindsOdd: true}, false},
		{"百の位 0", nil, Cond{HPHundredsEven: true}, true},
		{"百の位 9", func(s *State) { s.Sides[0].HP = 9950 }, Cond{HPHundredsEven: true}, false},
		{"未使用", nil, Cond{SkillUnused: true}, true},
		{"使用済み", func(s *State) { s.Sides[0].Used = map[string]bool{"a": true} }, Cond{SkillUnused: true}, false},
		{"使えない2つ", func(s *State) { s.Sides[0].Locked = map[string]int{"a": 1, "b": 4, "c": 0} }, Cond{LockedSkillsMin: 2}, true},
		{"使えない1つ", func(s *State) { s.Sides[0].Locked = map[string]int{"a": 1, "c": 0} }, Cond{LockedSkillsMin: 2}, false},
		{"割合が低い", func(s *State) { s.Sides[0].HP, s.Sides[1].HP = 4000, 5000 }, Cond{HPRatioBelowFoe: true}, true},
		{"同じ割合", nil, Cond{HPRatioBelowFoe: true}, false},
		{"両方を満たさない", func(s *State) { s.Sides[0].HP = 5000 }, Cond{HPMaxBP: 5000, TurnMax: 2}, false},
		{"祭壇では相手の条件は偽", func(s *State) { s.Solo = true }, Cond{FoeLacks: DefDown}, false},
		{"祭壇でも自分の条件は働く", func(s *State) { s.Solo = true }, Cond{HPMinBP: 5000}, true},
	}
	cfg := &Config{Rules: testRules(), Sides: [2]Spec{{MaxHP: 10000}, {MaxHP: 10000}}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := State{Turn: 3, Step: 1, Sides: [2]Fighter{{HP: 10000}, {HP: 10000}}}
			if c.set != nil {
				c.set(&s)
			}
			eq(t, Holds(cfg, &s, 0, "a", c.c), c.want)
		})
	}
	t.Run("攻撃を受ける側には使うスキルがない", func(t *testing.T) {
		s := State{Turn: 1, Sides: [2]Fighter{{HP: 1}, {HP: 1}}}
		eq(t, Holds(cfg, &s, 0, "", Cond{SkillUnused: true}), false)
	})
}

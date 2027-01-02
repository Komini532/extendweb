package battle

import "github.com/komini532/extendweb/server/internal/number"

// strike は、1回の攻撃のダメージを決める値。
type strike struct {
	Attack, PowerBP int64
	Atk, Def        []Buff
	Lucky           bool
}

// slotMult は1つの枠の倍率を積に掛ける。invert は防御側で、分子と分母を入れ替える。
// 溜めは攻撃側でだけ数え、低下とは相殺しない。
func slotMult(p *number.Product, r Rules, buffs []Buff, slot Slot, up, down Kind, invert bool) {
	net, charge := 0, 0
	for _, b := range buffs {
		if b.Slot != slot {
			continue
		}
		switch b.Kind {
		case up:
			net += b.Count
		case down:
			net -= b.Count
		case Charge:
			if !invert {
				charge += b.Count
			}
		}
	}
	num := number.BP + r.StackBP*int64(max(net, 0)+charge)
	den := number.BP + r.StackBP*int64(max(-net, 0))
	if invert {
		num, den = den, num
	}
	p.Mul(num, den)
}

// damage は当たった攻撃のダメージ。最低 1。
func damage(r Rules, s strike) int64 {
	p := number.New(s.Attack).Mul(s.PowerBP, number.BP)
	for _, slot := range []Slot{Blessing, Might, Gear} {
		slotMult(p, r, s.Atk, slot, AtkUp, AtkDown, false)
		slotMult(p, r, s.Def, slot, DefUp, DefDown, true)
	}
	if s.Lucky {
		p.Mul(r.LuckMulBP, number.BP)
	}
	return max(p.Floor(), 1)
}

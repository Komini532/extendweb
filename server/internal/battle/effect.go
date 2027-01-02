package battle

// fire は、行動と関係なく働く時期の祝福の効果を処理する。
func (e *engine) fire(at string, side int) { e.fireSkill(at, side, "") }

func (e *engine) fireSkill(at string, side int, skillID string) {
	for _, ef := range e.cfg.Sides[side].Blessings {
		if ef.At == at && ef.Do == DoGrant && Holds(e.cfg, e.s, side, skillID, ef.When) {
			e.grant(ef, Blessing, side, nil)
		}
	}
}

// apply は、行動のスキルと、行動した側の祝福のうち、時期と種類が合う効果を処理する。
// 条件は行動の直前の状態で判定する。外れたら、相手への効果は働かない。
func (e *engine) apply(a *action, at, do string) {
	e.applyFrom(a, a.skill.Effects, Might, at, do)
	e.applyFrom(a, e.cfg.Sides[a.side].Blessings, Blessing, at, do)
}

func (e *engine) applyFrom(a *action, effects []Effect, slot Slot, at, do string) {
	for _, ef := range effects {
		if ef.At != at || ef.Do != do || ef.Foe && !a.hit || !Holds(e.cfg, &a.pre, a.side, a.skill.ID, ef.When) {
			continue
		}
		e.grant(ef, slot, a.side, a)
	}
}

// grant はバフを付ける。「即時」は状態に残さず、行動 a にだけ働かせる。
func (e *engine) grant(ef Effect, slot Slot, side int, a *action) {
	f := &e.s.Sides[side]
	n := ef.Count
	switch ef.Scale {
	case ScaleTurn:
		n = min(e.s.Turn, ef.Cap)
	case ScaleAttackUses:
		n = min(f.AttackUses, ef.Cap)
	}
	if n == 0 || ef.Chance > 0 && !roll(e.rng, ef.Chance) {
		return
	}
	b := Buff{Kind: ef.Kind, Slot: slot, Count: n, Turns: ef.Turns}
	if ef.Instant {
		a.instant = append(a.instant, b)
		return
	}
	to := side
	if ef.Foe {
		to = 1 - side
	}
	e.s.Sides[to].Buffs = append(e.s.Sides[to].Buffs, b)
	e.emit(Event{Type: EvBuff, Side: to, Kind: b.Kind, Count: n})
}

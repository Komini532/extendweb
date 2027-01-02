package content

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/number"
)

// Rarities はオーラのレアリティ。出やすい順に並べる。
var Rarities = []string{"common", "rare", "epic", "mythic"}

var tags = []string{"attack", "charge", "guard", "none", TagEnemy}

// 働きごとに、書いてよい時期。ここにない組み合わせは、戦闘処理が見ないので誤りとする。
type timing map[string][]string

var (
	skillEffects = timing{
		battle.DoGrant:     {battle.AtOnAttack, battle.AtAfterAction},
		battle.DoDispel:    {battle.AtAfterAction},
		battle.DoLifesteal: {battle.AtAfterAction},
	}
	gearEffects = timing{
		battle.DoModifier: {battle.AtPassive},
		battle.DoLoseHP:   {battle.AtAfterAction},
	}
	blessingEffects = timing{
		battle.DoGrant: {battle.AtBattleStart, battle.AtTurnStart, battle.AtBeforeAction, battle.AtOnAttack,
			battle.AtAfterAction, battle.AtOnSupport, battle.AtOnStruck},
		battle.DoHeal:    {battle.AtBattleEnd},
		battle.DoReflect: {battle.AtOnStruck},
		battle.DoBarrier: {battle.AtBattleStart},
		battle.DoExtend:  {battle.AtTurnEnd},
		battle.DoEndure:  {battle.AtLethal},
		battle.DoReroll:  {battle.AtPassive},
	}
)

func (l *loader) checkRules(r Rules) {
	const file = "rules.toml"
	if r.Level.Cap < 1 || len(r.Level.Need) != r.Level.Cap-1 {
		l.fail(file, "レベル", "need", "need は cap より1つ少ない %d 個が必要だが、%d 個ある", r.Level.Cap-1, len(r.Level.Need))
	}
	for i, n := range r.Level.Need {
		if n <= 0 {
			l.fail(file, "レベル", "need", "%d 番目が正の数でない", i+1)
		}
	}
	if r.Level.Base <= 0 || r.Level.GrowthBP < 0 {
		l.fail(file, "レベル", "base", "base は正、growth_bp は 0 以上にする")
	}
	if r.HabitBP < 0 || r.HabitBP > 10000 {
		l.fail(file, "癖", "habit_bp", "0〜10000 にする: %d", r.HabitBP)
	}
	ev := r.Events
	for _, bp := range []int64{ev.RestHealBP, ev.DealCostBP, ev.StoryHealBP} {
		if bp <= 0 || bp >= number.BP {
			l.fail(file, "出来事", "events", "割合は 1〜9999 にする: %d", bp)
		}
	}
	if ev.StrongHPTimes < 1 || ev.StrongHPTimes > 100 {
		l.fail(file, "出来事", "events", "strong_hp_times は 1〜100 にする: %d", ev.StrongHPTimes)
	}
	b := r.Battle
	if b.StackBP <= 0 || b.LuckMulBP <= 0 || b.LuckBaseBP < 0 || b.LuckStepBP < 0 || b.RerunStepBP < 0 || b.RerunMax < 0 {
		l.fail(file, "戦闘", "battle", "負の値か、0 にできない値がある")
	}
	if b.RerunStepBP*b.RerunMax >= 10000 {
		l.fail(file, "戦闘", "rerun_max", "再行動が必ず起きて、ターンが終わらなくなる")
	}
}

func (l *loader) checkBuffs(buffs []Buff) {
	const file = "buffs.toml"
	for _, b := range buffs {
		if !slices.Contains(battle.Kinds, b.ID) {
			l.fail(file, "バフ", string(b.ID), "戦闘処理が知らないバフ")
		}
	}
	for _, k := range battle.Kinds {
		if !slices.ContainsFunc(buffs, func(b Buff) bool { return b.ID == k }) {
			l.fail(file, "バフ", string(k), "定義がない")
		}
	}
}

func (l *loader) checkSkills(skills []Skill) {
	const file, kind = "skills.toml", "スキル"
	if !slices.ContainsFunc(skills, func(s Skill) bool { return s.ID == AttackSkill && s.PowerBP > 0 && s.CT == 0 && s.ICT == 0 }) {
		l.fail(file, kind, AttackSkill, "いつでも使える攻撃として定義する")
	}
	for _, s := range skills {
		if !slices.Contains(tags, s.Tag) {
			l.fail(file, kind, s.ID, "知らない tag: %q", s.Tag)
		}
		if s.HitBP < 0 || s.HitBP > 10000 {
			l.fail(file, kind, s.ID, "hit_bp は 0〜10000 にする: %d", s.HitBP)
		}
		if s.PowerBP < 0 {
			l.fail(file, kind, s.ID, "power_bp が負: %d", s.PowerBP)
		}
		if s.CT < 0 || s.ICT < 0 {
			l.fail(file, kind, s.ID, "ct か ict が負")
		}
		l.checkEffects(file, kind, s.ID, s.Effects, skillEffects)
	}
}

func (l *loader) checkEquipment(items []Equipment) {
	for _, e := range items {
		l.checkEffects("equipment.toml", "装備", e.ID, e.Effects, gearEffects)
	}
}

func (l *loader) checkAuras(auras []Aura) {
	const file, kind = "auras.toml", "オーラ"
	for _, a := range auras {
		if !slices.Contains(Rarities, a.Rarity) {
			l.fail(file, kind, a.ID, "知らない rarity: %q", a.Rarity)
		}
		if len(a.Levels) != MaxAuraLevel {
			l.fail(file, kind, a.ID, "levels は %d つ必要だが、%d つある", MaxAuraLevel, len(a.Levels))
		}
		for i, lv := range a.Levels {
			l.checkEffects(file, fmt.Sprintf("Lv%d のオーラ", i+1), a.ID, lv.Effects, blessingEffects)
		}
	}
}

func (l *loader) checkEnemies(c *Catalog, enemies []Enemy) {
	const file, kind = "enemies.toml", "敵"
	for _, e := range enemies {
		if !slices.Contains([]string{RankZako, RankStrong, RankBoss}, e.Rank) {
			l.fail(file, kind, e.ID, "知らない rank: %q", e.Rank)
		}
		if e.Exp < 0 {
			l.fail(file, kind, e.ID, "exp が負: %d", e.Exp)
		}
		always := false // いつでも使えるスキルがあるか
		for i, id := range e.Skills {
			sk, ok := c.Skills[id]
			if !ok {
				l.fail(file, kind, e.ID, "存在しないスキル: %q", id)
			}
			if slices.Contains(e.Skills[:i], id) {
				l.fail(file, kind, e.ID, "同じスキルが2つある: %q", id)
			}
			always = always || ok && sk.CT == 0 && sk.ICT == 0
		}
		if !always {
			l.fail(file, kind, e.ID, "ct も ict もないスキルが1つは必要")
		}
		for _, id := range e.Gear {
			if _, ok := c.Equipment[id]; !ok {
				l.fail(file, kind, e.ID, "存在しない装備: %q", id)
			}
		}
		for i, h := range e.Habit {
			if !slices.Contains(e.Skills, h.Skill) {
				l.fail(file, kind, e.ID, "habit の %d 番目のスキルを持っていない: %q", i+1, h.Skill)
			}
			for _, msg := range condErrors(h.When) {
				l.fail(file, kind, e.ID, "habit の %d 番目: %s", i+1, msg)
			}
		}
		if n := len(e.Habit); n == 0 || !reflect.ValueOf(e.Habit[n-1].When).IsZero() {
			l.fail(file, kind, e.ID, "habit の最後には、条件のない行を書く")
		}
		l.checkEffects(file, kind, e.ID, e.Traits, blessingEffects)
	}
}

func (l *loader) checkTables(tables map[string]map[string]int) {
	const file, kind = "venues.toml", "割合"
	if _, ok := tables[TableHigh]; !ok {
		l.fail(file, kind, TableHigh, "定義がない")
	}
	for _, name := range slices.Sorted(maps.Keys(tables)) {
		for _, r := range slices.Sorted(maps.Keys(tables[name])) {
			if !slices.Contains(Rarities, r) {
				l.fail(file, kind, name, "知らないレアリティ: %q", r)
			}
			if tables[name][r] < 0 {
				l.fail(file, kind, name, "%s が負", r)
			}
		}
		for _, r := range Rarities { // 0 を許すと、そのレアリティのオーラしか残らないときに3択が出せない
			if tables[name][r] == 0 {
				l.fail(file, kind, name, "%s の割合は正の数にする", r)
			}
		}
	}
}

// 1つの舞台に必要なオーラの種類。これだけあれば、道中の最後まで3つの選択肢を出せる。
const minAuras = 8

func (l *loader) checkVenues(c *Catalog, venues []Venue) {
	const file, kind = "venues.toml", "舞台"
	for _, v := range venues {
		if v.Kind != KindRegion && v.Kind != KindStage {
			l.fail(file, kind, v.ID, "知らない kind: %q", v.Kind)
		}
		if v.Level < 1 || v.Departure < 0 || v.Altar < 0 {
			l.fail(file, kind, v.ID, "level は 1 以上、departure と altar は 0 以上にする")
		}
		if v.Events < 0 || v.Events > len(v.Route)+1 {
			l.fail(file, kind, v.ID, "events は、並ばないように %d 以下にする: %d", len(v.Route)+1, v.Events)
		}
		if len(v.Route) == 0 {
			l.fail(file, kind, v.ID, "route に敵がいない")
		}
		for i, enc := range append(slices.Clone(v.Route), v.Last) {
			if _, ok := c.Enemies[enc.Enemy]; !ok {
				l.fail(file, kind, v.ID, "%d 番目の敵が存在しない: %q", i+1, enc.Enemy)
			}
			if enc.HP <= 0 || enc.HP > number.Max || enc.Attack <= 0 || enc.Attack > number.Max {
				l.fail(file, kind, v.ID, "%d 番目の敵の hp と attack は正の数にする", i+1)
			}
		}
		if _, ok := c.Enemies[v.Strong]; !ok && (v.Events > 0 || v.Strong != "") {
			l.fail(file, kind, v.ID, "strong の敵が存在しない: %q", v.Strong)
		}
		for i, id := range v.Auras {
			if _, ok := c.Auras[id]; !ok {
				l.fail(file, kind, v.ID, "存在しないオーラ: %q", id)
			}
			if slices.Contains(v.Auras[:i], id) {
				l.fail(file, kind, v.ID, "同じオーラが2つある: %q", id)
			}
		}
		if len(v.Auras) < minAuras {
			l.fail(file, kind, v.ID, "オーラは %d 種以上にする: %d 種", minAuras, len(v.Auras))
		}
		if _, ok := c.Tables[v.Table]; !ok {
			l.fail(file, kind, v.ID, "知らない table: %q", v.Table)
		}
		if _, ok := c.Equipment[v.UnlockEquipment]; !ok && v.UnlockEquipment != "" {
			l.fail(file, kind, v.ID, "存在しない装備: %q", v.UnlockEquipment)
		}
		if _, ok := c.Skills[v.UnlockSkill]; !ok && v.UnlockSkill != "" {
			l.fail(file, kind, v.ID, "存在しないスキル: %q", v.UnlockSkill)
		}
	}
}

func (l *loader) checkEffects(file, kind, id string, effects []battle.Effect, allowed timing) {
	for i, ef := range effects {
		for _, msg := range effectErrors(ef, allowed) {
			l.fail(file, kind, id, "%d 番目の効果: %s", i+1, msg)
		}
	}
}

func effectErrors(ef battle.Effect, allowed timing) (errs []string) {
	add := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }

	ats, ok := allowed[ef.Do]
	switch {
	case !slices.Contains(battle.Dos, ef.Do):
		add("知らない do: %q", ef.Do)
	case !ok:
		add("ここには書けない do: %q", ef.Do)
	case !slices.Contains(battle.Ats, ef.At):
		add("知らない at: %q", ef.At)
	case !slices.Contains(ats, ef.At):
		add("%q は at = %q では働かない", ef.Do, ef.At)
	}
	if ef.Chance < 0 || ef.Chance > 10000 || ef.AgainBP < 0 || ef.AgainBP > 10000 {
		add("chance_bp と again_bp は 0〜10000 にする")
	}
	if ef.Count < 0 || ef.Turns < 0 || ef.Cap < 0 || ef.BP < 0 {
		add("count、turns、cap、bp は 0 以上にする")
	}
	if !slices.Contains(battle.Scales, ef.Scale) {
		add("知らない scale: %q", ef.Scale)
	}

	switch ef.Do {
	case battle.DoGrant:
		spans := 0
		for _, on := range []bool{ef.Turns > 0, ef.Instant, ef.Lasting} {
			if on {
				spans++
			}
		}
		if spans != 1 {
			add("turns、instant、lasting のうち、ちょうど1つを書く")
		}
		if onAttack := ef.At == battle.AtOnAttack; onAttack && !ef.Instant {
			add("on_attack の付与は instant にする")
		}
		if ef.Instant && (ef.Foe || !slices.Contains([]string{battle.AtOnAttack, battle.AtAfterAction, battle.AtOnSupport}, ef.At)) {
			add("instant は、自分の行動の効果にだけ書ける")
		}
		if (ef.Scale == "") == (ef.Count == 0) || (ef.Scale == "") != (ef.Cap == 0) {
			add("count か、scale と cap の組の、どちらか一方を書く")
		}
		if !slices.Contains(battle.Kinds, ef.Kind) || ef.Kind == battle.Barrier {
			add("付与できない kind: %q", ef.Kind)
		}
	case battle.DoModifier:
		if !slices.Contains([]battle.Kind{battle.AtkUp, battle.AtkDown, battle.DefUp, battle.DefDown}, ef.Kind) || ef.Count == 0 {
			add("modifier は、攻撃か防御の kind と count を書く: %q", ef.Kind)
		}
	case battle.DoHeal, battle.DoLoseHP, battle.DoLifesteal, battle.DoReflect, battle.DoBarrier:
		if ef.BP == 0 {
			add("bp を書く")
		}
	}
	errs = append(errs, condErrors(ef.When)...)
	return errs
}

func condErrors(c battle.Cond) (errs []string) {
	add := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	for _, k := range []battle.Kind{c.SelfHas, c.FoeHas, c.FoeLacks} {
		if k != "" && !slices.Contains(battle.Kinds, k) {
			add("条件に知らないバフ: %q", k)
		}
	}
	if c.TurnMod < 0 || (c.TurnMod == 0) != (len(c.TurnRem) == 0) ||
		slices.ContainsFunc(c.TurnRem, func(r int) bool { return r < 0 || r >= c.TurnMod }) {
		add("turn_rem は、0 以上 turn_mod 未満の数を1つ以上書く")
	}
	if c.TurnMax < 0 || c.LockedSkillsMin < 0 {
		add("turn_max と locked_skills_min は 0 以上にする")
	}
	if c.HPMinBP < 0 || c.HPMinBP > 10000 || c.HPMaxBP < 0 || c.HPMaxBP > 10000 {
		add("hp_min_bp と hp_max_bp は 0〜10000 にする")
	}
	return errs
}

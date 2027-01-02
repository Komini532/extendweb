package sim

import (
	"math/rand/v2"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
	"github.com/komini532/extendweb/server/internal/run"
)

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func loadCatalog(t *testing.T) *content.Catalog {
	t.Helper()
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

var chargeBuild = Setup([]string{"charge", "deer_scare", "shield", "steal"}, []string{"watch", "wallet"})

func TestRunManyIsReproducible(t *testing.T) {
	c := loadCatalog(t)
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	one := RunMany(c, "meadow", 10, chargeBuild, 40, 7)
	runtime.GOMAXPROCS(4)
	four := RunMany(c, "meadow", 10, chargeBuild, 40, 7)
	eq(t, reflect.DeepEqual(one, four), true)
	eq(t, reflect.DeepEqual(one, RunMany(c, "meadow", 10, chargeBuild, 40, 8)), false)
}

func TestRunManyResult(t *testing.T) {
	c := loadCatalog(t)
	for _, r := range RunMany(c, "meadow", 30, chargeBuild, 200, 1) {
		switch r.Outcome {
		case run.Cleared:
			eq(t, r.Shot > 0 && r.Hit > 0 && r.Best == max(r.Hit, r.Shot), true)
			eq(t, r.Exp == 160 || r.Exp == 190, true)
			eq(t, len(r.Turns) == 7 || len(r.Turns) == 8, true)
			eq(t, r.LostTo, "")
			eq(t, r.HPLeft > 0, true)
		case run.Lost:
			eq(t, r.Shot, 0)
			eq(t, r.Best, r.Hit)
			eq(t, r.LostTo != "", true)
			eq(t, r.HPLeft, 0)
		default:
			t.Errorf("結末 %q", r.Outcome)
		}
		eq(t, r.Gear.Hits[0] > 0 && r.Gear.On[0] <= r.Gear.Hits[0] && r.Gear.On[1] <= r.Gear.Hits[1], true)
	}
}

// turtle は、シールドと溜めるだけを使い、決して攻撃しない方針。
type turtle struct{ Policy }

func (turtle) Battle(cfg *battle.Config, s *battle.State, side int, _ battle.Rand) string {
	if slices.Contains(battle.Usable(cfg, s, side), "shield") {
		return "shield"
	}
	return "charge"
}

func TestUndecidedStops(t *testing.T) {
	c := loadCatalog(t)
	p := run.Player{Skills: []string{"charge", "deer_scare", "shield", "steal"}}
	d := Duel(c, p, p, turtle{}, turtle{}, 10, 1)
	eq(t, d.Undecided, 10)
	eq(t, d.Wins, [2]int{})
	eq(t, d.Turns[0], MaxTurns)

	for _, r := range RunMany(c, "meadow", 30, turtle{chargeBuild}, 10, 1) {
		if r.Outcome != Undecided && r.Outcome != run.Lost {
			t.Errorf("結末 %q", r.Outcome)
		}
	}
}

func TestDuelIsFair(t *testing.T) {
	c := loadCatalog(t)
	p := run.Player{Level: 30, Skills: []string{"charge", "deer_scare", "shield", "steal"}, Gear: []string{"watch", "wallet"}}
	d := Duel(c, p, p, chargeBuild, chargeBuild, 2000, 1)
	eq(t, d.Wins[0]+d.Wins[1]+d.Undecided, 2000)
	eq(t, len(d.Turns), 2000)
	if diff := d.Wins[0] - d.Wins[1]; diff < -200 || diff > 200 {
		t.Errorf("同じ構成なのに勝敗が偏った: %v", d.Wins)
	}
	p.Level = 1
	eq(t, reflect.DeepEqual(d, Duel(c, p, p, chargeBuild, chargeBuild, 2000, 1)), true) // レベルは反映しない
}

func TestNaiveUsesStarterOnly(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(1, 0))
	skills, gear := map[string]int{}, map[string]int{}
	for range 1000 {
		p := Naive.Loadout(c, rng)
		p.Level = 1
		if _, err := run.Start(c, "meadow", p, rng); err != nil {
			t.Fatal(err)
		}
		for _, id := range p.Skills {
			skills[id]++
		}
		for _, id := range p.Gear {
			gear[id]++
		}
	}
	// 初めから使えるスキル8種から4つ、装備4種から2つ
	eq(t, len(skills), 8)
	eq(t, len(gear), 4)
	for id, n := range skills {
		if n < 430 || n > 570 {
			t.Errorf("%s: %d/1000", id, n)
		}
	}
	for _, id := range []string{"target", "sanctuary", "afterglow", "hammer_fall", "rampage", "attack"} {
		eq(t, skills[id], 0)
	}
	for _, id := range []string{"map", "scale", "bell", "die"} {
		eq(t, gear[id], 0)
	}
}

func TestSetupBattleRules(t *testing.T) {
	c := loadCatalog(t)
	spec := run.PlayerSpec(c, run.Player{Level: 1, Skills: []string{"charge", "deer_scare", "shield", "steal"}})
	cfg := &battle.Config{Rules: c.Rules.Battle, Sides: [2]battle.Spec{spec, spec}}
	rng := rand.New(rand.NewPCG(1, 0))
	fresh := func(lead int) battle.State {
		for {
			if s, _ := battle.Start(cfg, rng); battle.Lead(&s) == lead {
				return s
			}
		}
	}
	strong := []battle.Buff{{Kind: battle.AtkUp, Slot: battle.Might, Count: 2, Turns: 2}}
	cases := []struct {
		name string
		lead int
		edit func(s *battle.State)
		want string
	}{
		{"倒せるなら CT の短い攻撃", 0, func(s *battle.State) { s.Sides[1].HP = 100; s.Sides[0].Locked = map[string]int{} }, "attack"},
		{"通常攻撃で足りなければ強い攻撃", 0, func(s *battle.State) { s.Sides[1].HP = 200; s.Sides[0].Locked = map[string]int{} }, "deer_scare"},
		{"倒せるなら守らない", 0, func(s *battle.State) { s.Sides[1].HP = 100; s.Sides[1].Buffs = strong }, "attack"},
		{"相手が強まっていて、自分が先なら守る", 0, func(s *battle.State) { s.Sides[1].Buffs = strong }, "shield"},
		{"相手が先なら守らない", 1, func(s *battle.State) { s.Sides[1].Buffs = strong }, "charge"},
		{"祝福で強いだけなら守らない", 0, func(s *battle.State) {
			s.Sides[1].Buffs = []battle.Buff{{Kind: battle.AtkUp, Slot: battle.Blessing, Count: 4}}
		}, "charge"},
		{"溜めが足りなければ溜める", 0, func(s *battle.State) {
			s.Sides[0].Buffs = []battle.Buff{{Kind: battle.Charge, Slot: battle.Might, Count: 3, Turns: 3}}
		}, "charge"},
		{"溜まったら最大の攻撃", 0, func(s *battle.State) {
			s.Sides[0].Buffs = []battle.Buff{{Kind: battle.Charge, Slot: battle.Might, Count: 6, Turns: 3}}
			s.Sides[0].Locked = map[string]int{}
		}, "deer_scare"},
		{"溜めきったら、守るより先に撃つ", 0, func(s *battle.State) {
			s.Sides[0].Buffs = []battle.Buff{{Kind: battle.Charge, Slot: battle.Might, Count: 6, Turns: 3}}
			s.Sides[1].Buffs = strong
		}, "steal"},
		{"半分を削れるなら溜めない", 0, func(s *battle.State) { s.Sides[1].HP = 150 }, "steal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := fresh(tc.lead)
			tc.edit(&s)
			eq(t, chargeBuild.Battle(cfg, &s, 0, rng), tc.want)
		})
	}
}

func TestSetupChoices(t *testing.T) {
	c := loadCatalog(t)
	s := &run.State{MaxHP: 10000, HP: 5999, Event: run.EventRest}
	eq(t, chargeBuild.Event(c, s, nil), run.OptHeal)
	s.HP = 6000
	eq(t, chargeBuild.Event(c, s, nil), run.OptTrain)
	s.Event = run.EventDeal
	eq(t, chargeBuild.Event(c, s, nil), run.OptAccept)
	s.HP = 5999
	eq(t, chargeBuild.Event(c, s, nil), run.OptDecline)

	s.Offers = []string{"thistle", "dayflower", "sunflower"}
	eq(t, chargeBuild.PickAura(c, s, nil), 1)
	s.Auras = map[string]int{"sunflower": 1}
	eq(t, chargeBuild.PickAura(c, s, nil), 2)
	s.Offers = []string{"woodsorrel", "pampas", "bee"}
	eq(t, chargeBuild.PickAura(c, s, nil), 0)

	s.Player.Skills = []string{"charge", "deer_scare", "shield", "overdrive"}
	eq(t, chargeBuild.Altar(c, s, nil), "deer_scare")
}

func TestNaiveDealNeedsHP(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(1, 0))
	s := &run.State{MaxHP: 10000, HP: 1500, Event: run.EventDeal}
	for range 50 {
		eq(t, Naive.Event(c, s, rng), run.OptDecline)
	}
}

// 代表の型は、構成に入れたスキルをすべて使う。使わないスキルがあると、その型を測ったことにならない。
func TestStylesUseEverySkill(t *testing.T) {
	c := loadCatalog(t)
	for _, s := range duelStyles {
		used := map[string]int{}
		for _, x := range RunMany(c, "meadow", 10, s.policy, 100, 1) {
			for id, n := range x.Used {
				used[id] += n
			}
		}
		for _, id := range s.player.Skills {
			if used[id] < 20 {
				t.Errorf("%s: %s を %d 回しか使わない", s.name, id, used[id])
			}
		}
	}
}

func TestSetupSupportSkills(t *testing.T) {
	c := loadCatalog(t)
	choose := func(skills []string, edit func(s *battle.State)) string {
		spec := run.PlayerSpec(c, run.Player{Level: 1, Skills: skills})
		cfg := &battle.Config{Rules: c.Rules.Battle, Sides: [2]battle.Spec{spec, spec}}
		rng := rand.New(rand.NewPCG(1, 0))
		s, _ := battle.Start(cfg, rng)
		if edit != nil {
			edit(&s)
		}
		return Setup(skills, nil).Battle(cfg, &s, 0, rng)
	}
	attack := []string{"rising", "guard_break", "overdrive", "shield"}
	eq(t, choose(attack, nil), "rising")
	eq(t, choose(attack, func(s *battle.State) { s.Sides[0].Locked = map[string]int{"rising": 1} }), "overdrive")
	eq(t, choose(attack, func(s *battle.State) { s.Sides[0].Locked = map[string]int{"rising": 1, "overdrive": 1} }), "guard_break")

	guard := []string{"shield", "counter", "steal", "sanctuary"}
	locked := map[string]int{"sanctuary": 1}
	eq(t, choose(guard, func(s *battle.State) { s.Sides[0].Locked = locked }), "counter")
	// 相手がもう動いた後は、攻撃を受けないのでカウンターを待たない
	eq(t, choose(guard, func(s *battle.State) { s.Sides[0].Locked = locked; s.Awaiting = [2]bool{true, false} }), "steal")

	// 溜めた分を、威力の低いスキルで使わない
	charged := func(s *battle.State) {
		s.Sides[0].Buffs = []battle.Buff{{Kind: battle.Charge, Slot: battle.Might, Count: 6, Turns: 3}}
	}
	eq(t, choose([]string{"charge", "rising", "counter", "guard_break"}, charged), "attack")
	eq(t, choose([]string{"charge", "afterglow", "counter", "guard_break"}, charged), "afterglow")
}

// 溜め型どうしが、守りと溜めだけを繰り返して終わらない、ということがない。
func TestChargeMirrorAttacks(t *testing.T) {
	c := loadCatalog(t)
	d := Duel(c, chargeStyle.player, chargeStyle.player, chargeStyle.policy, chargeStyle.policy, 200, 1)
	for i, n := range d.Gear.Hits {
		if n < 200*3 {
			t.Errorf("向き %d の攻撃が少ない: 200 戦で %d 回", i, n)
		}
	}
}

func TestPercentile(t *testing.T) {
	var v []int64
	for i := int64(100); i >= 1; i-- {
		v = append(v, i)
	}
	eq(t, Percentile(v, 50), 50)
	eq(t, Percentile(v, 99), 99)
	eq(t, Percentile(v, 100), 100)
	eq(t, v[0], 100) // 渡した順を変えない
	eq(t, Percentile([]int64{7}, 50), 7)
	eq(t, Percentile(nil, 50), 0)
}

package battle

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

const noLuck = 9999

func testSkills() []Skill {
	return []Skill{
		{ID: "attack", PowerBP: 10000, HitBP: 10000},
		{ID: "weak", PowerBP: 10000, HitBP: 7000, CT: 1},
		{ID: "ct1", PowerBP: 10000, HitBP: 10000, CT: 1},
		{ID: "ict3", PowerBP: 10000, HitBP: 10000, ICT: 3},
		{ID: "last", PowerBP: 10000, HitBP: 10000, ActsLast: true},
		{ID: "again", PowerBP: 10000, HitBP: 10000, Effects: []Effect{{At: AtAfterAction, Do: DoGrant, Kind: Rerun, Count: 6, Instant: true}}},
		{ID: "up2", HitBP: 10000, Effects: []Effect{{At: AtAfterAction, Do: DoGrant, Kind: AtkUp, Count: 1, Turns: 2}}},
		{ID: "wait", HitBP: 10000},
	}
}

func testConfig() *Config {
	sp := Spec{Attack: 100, MaxHP: 10000, HP: 10000, Skills: testSkills()}
	return &Config{Rules: testRules(), Sides: [2]Spec{sp, sp}}
}

func begin(cfg *Config, lead int) State {
	s, _ := Start(cfg, &script{[]int{lead}})
	return s
}

// play は1回の選択を処理する。用意した乱数は、ちょうど使い切らなければならない。
func play(t *testing.T, cfg *Config, s State, a0, a1 string, rolls ...int) (State, []Event) {
	t.Helper()
	r := &script{rolls}
	next, ev, err := Resolve(cfg, s, [2]string{a0, a1}, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.vals) != 0 {
		t.Errorf("使わなかった乱数: %v", r.vals)
	}
	return next, ev
}

func pick(ev []Event, typ string) []Event {
	return slices.DeleteFunc(slices.Clone(ev), func(e Event) bool { return e.Type != typ })
}

// order は、行動した側を起きた順に並べる。
func order(ev []Event) (sides []int) {
	for _, e := range pick(ev, EvAction) {
		sides = append(sides, e.Side)
	}
	return
}

func eqOrder(t *testing.T, ev []Event, want ...int) {
	t.Helper()
	if got := order(ev); !slices.Equal(got, want) {
		t.Errorf("行動の順 %v, want %v", got, want)
	}
}

func TestInitiativeAlternates(t *testing.T) {
	cfg := testConfig()
	s := begin(cfg, 1)
	for _, want := range []int{1, 0, 1, 0} {
		eq(t, Lead(&s), want)
		var ev []Event
		s, ev = play(t, cfg, s, "attack", "attack", noLuck, noLuck)
		eqOrder(t, ev, want, 1-want)
	}
	eq(t, s.Turn, 5)
}

func TestActsLast(t *testing.T) {
	cfg := testConfig()
	s := begin(cfg, 0)
	next, ev := play(t, cfg, s, "last", "attack", noLuck, noLuck)
	eqOrder(t, ev, 1, 0)
	eq(t, Lead(&next), 1)
	_, ev = play(t, cfg, s, "last", "last", noLuck, noLuck)
	eqOrder(t, ev, 0, 1)
	_, ev = play(t, cfg, s, "attack", "last", noLuck, noLuck)
	eqOrder(t, ev, 0, 1)
}

func TestDamageAndLuck(t *testing.T) {
	cfg := testConfig()
	s, ev := play(t, cfg, begin(cfg, 0), "attack", "attack", 499, 500)
	hits := pick(ev, EvHit)
	eq(t, hits[0].Damage, 200)
	eq(t, hits[0].Lucky, true)
	eq(t, hits[1].Damage, 100)
	eq(t, hits[1].Lucky, false)
	eq(t, s.Sides[1].HP, 9800)
	eq(t, s.Sides[0].HP, 9900)
	eq(t, s.Sides[0].AttackUses, 1)
}

func TestMiss(t *testing.T) {
	cfg := testConfig()
	s, ev := play(t, cfg, begin(cfg, 0), "weak", "wait", 6999, noLuck)
	eq(t, len(pick(ev, EvHit)), 1)
	eq(t, s.Sides[1].HP, 9900)

	s, ev = play(t, cfg, begin(cfg, 0), "weak", "wait", 7000)
	eq(t, len(pick(ev, EvHit)), 0)
	eq(t, len(pick(ev, EvMiss)), 1)
	eq(t, s.Sides[1].HP, 10000)
	eq(t, s.Sides[1].HitThisTurn, false)
	eq(t, slices.Contains(Usable(cfg, &s, 0), "weak"), false)
	eq(t, s.Sides[0].AttackUses, 1)
}

func TestMissAppliesOnlySelfEffects(t *testing.T) {
	cfg := testConfig()
	cfg.Sides[0].Skills = append(cfg.Sides[0].Skills, Skill{ID: "both", PowerBP: 10000, HitBP: 7000, Effects: []Effect{
		{At: AtAfterAction, Do: DoGrant, Kind: AtkUp, Count: 1, Turns: 2},
		{At: AtAfterAction, Do: DoGrant, Kind: DefDown, Count: 1, Turns: 2, Foe: true},
	}})
	s, _ := play(t, cfg, begin(cfg, 0), "both", "wait", 7000)
	eq(t, has(&s.Sides[0], AtkUp), true)
	eq(t, has(&s.Sides[1], DefDown), false)
	s, _ = play(t, cfg, begin(cfg, 0), "both", "wait", 6999, noLuck)
	eq(t, has(&s.Sides[1], DefDown), true)
}

func TestCooldown(t *testing.T) {
	cfg := testConfig()
	s, _ := play(t, cfg, begin(cfg, 0), "ct1", "wait", noLuck)
	eq(t, slices.Contains(Usable(cfg, &s, 0), "ct1"), false)
	s, _ = play(t, cfg, s, "wait", "wait")
	eq(t, slices.Contains(Usable(cfg, &s, 0), "ct1"), true)
}

func TestInitialCooldown(t *testing.T) {
	cfg := testConfig()
	s := begin(cfg, 0)
	for range 3 {
		eq(t, slices.Contains(Usable(cfg, &s, 0), "ict3"), false)
		s, _ = play(t, cfg, s, "wait", "wait")
	}
	eq(t, s.Turn, 4)
	eq(t, slices.Contains(Usable(cfg, &s, 0), "ict3"), true)
}

func TestBuffDuration(t *testing.T) {
	cfg := testConfig()
	// 相手が自分に付けたバフは、同じターンの後の行動から働く
	cfg.Sides[0].Skills = append(cfg.Sides[0].Skills, Skill{ID: "expose", HitBP: 10000, Effects: []Effect{
		{At: AtAfterAction, Do: DoGrant, Kind: AtkUp, Count: 1, Turns: 2, Foe: true},
	}})
	s, ev := play(t, cfg, begin(cfg, 0), "expose", "attack", noLuck)
	eq(t, pick(ev, EvHit)[0].Damage, 150)
	s, ev = play(t, cfg, s, "wait", "attack", noLuck)
	eq(t, pick(ev, EvHit)[0].Damage, 150)
	eq(t, len(s.Sides[1].Buffs), 0)
	_, ev = play(t, cfg, s, "wait", "attack", noLuck)
	eq(t, pick(ev, EvHit)[0].Damage, 100)
}

func TestRerunIsImmediate(t *testing.T) {
	cfg := testConfig()
	s, ev := play(t, cfg, begin(cfg, 0), "again", "attack", noLuck, 2999)
	eqOrder(t, ev, 0)
	eq(t, len(pick(ev, EvRerun)), 1)
	eq(t, s.Sides[0].HP, 10000)
	eq(t, s.Turn, 1)
	eq(t, s.Step, 2)
	eq(t, s.Awaiting, [2]bool{true, false})
	eq(t, len(s.Queued), 1)
	eq(t, s.Queued[0], Queued{1, "attack"})
	eq(t, FoeToAct(&s, 0), true)
	s, ev = play(t, cfg, s, "attack", "", noLuck, noLuck)
	eqOrder(t, ev, 0, 1)
	eq(t, s.Turn, 2)
	eq(t, s.Step, 1)
	eq(t, s.Awaiting, [2]bool{true, true})
	eq(t, s.Sides[0].HP, 9900)
	eq(t, s.Sides[1].HP, 9800)
}

func TestRerunMiss(t *testing.T) {
	cfg := testConfig()
	s, ev := play(t, cfg, begin(cfg, 0), "again", "attack", noLuck, 3000, noLuck)
	eqOrder(t, ev, 0, 1)
	eq(t, s.Turn, 2)
}

func TestRerunChains(t *testing.T) {
	cfg := testConfig()
	s, _ := play(t, cfg, begin(cfg, 0), "again", "again", noLuck, 2999)
	s, _ = play(t, cfg, s, "again", "", noLuck, 2999)
	eq(t, s.Step, 3)
	// 先手の連鎖が終わると後手が動き、そのすぐ後に後手の再行動が来る
	s, ev := play(t, cfg, s, "wait", "", noLuck, 2999)
	eqOrder(t, ev, 0, 1)
	eq(t, s.Awaiting, [2]bool{false, true})
	eq(t, s.Turn, 1)
	eq(t, FoeToAct(&s, 1), false)
	s, ev = play(t, cfg, s, "", "attack", noLuck)
	eqOrder(t, ev, 1)
	eq(t, s.Turn, 2)
}

// 再行動は16個（80%）までしか数えない。
func TestRerunCap(t *testing.T) {
	cfg := testConfig()
	for _, rolls := range [][]int{{noLuck, 7999}, {noLuck, 8000, noLuck}} {
		s := begin(cfg, 0)
		s.Sides[0].Buffs = []Buff{{Kind: Rerun, Slot: Might, Count: 20, Turns: 3}}
		_, ev := play(t, cfg, s, "attack", "attack", rolls...)
		eq(t, len(pick(ev, EvRerun)) == 1, rolls[1] == 7999)
	}
}

func TestRerunIgnoresActsLast(t *testing.T) {
	cfg := testConfig()
	s, _ := play(t, cfg, begin(cfg, 0), "again", "attack", noLuck, 2999)
	_, ev := play(t, cfg, s, "last", "", noLuck, noLuck)
	eqOrder(t, ev, 0, 1)
}

func TestFoeToActWhileChoosing(t *testing.T) {
	cfg := testConfig()
	s := begin(cfg, 1)
	eq(t, FoeToAct(&s, 1), true)
	eq(t, FoeToAct(&s, 0), false)
}

func TestOverkillShownInFull(t *testing.T) {
	cfg := testConfig()
	cfg.Sides[1].HP = 30
	s, ev := play(t, cfg, begin(cfg, 0), "attack", "attack", noLuck)
	hit := pick(ev, EvHit)[0]
	eq(t, hit.Damage, 100)
	eq(t, hit.Final, true)
	eqOrder(t, ev, 0)
	eq(t, s.Sides[1].HP, 0)
	eq(t, s.Over, true)
	eq(t, s.Winner, 0)
	eq(t, s.Awaiting, [2]bool{})
	eq(t, len(pick(ev, EvOver)), 1)
}

func TestKillingBlowDoesNotRerun(t *testing.T) {
	cfg := testConfig()
	cfg.Sides[1].HP = 30
	s, _ := play(t, cfg, begin(cfg, 0), "again", "attack", noLuck)
	eq(t, s.Over, true)
}

func TestRejectsBadActions(t *testing.T) {
	cfg := testConfig()
	fresh := begin(cfg, 0)
	used, _ := play(t, cfg, fresh, "ct1", "wait", noLuck)
	waiting, _ := play(t, cfg, fresh, "again", "attack", noLuck, 2999)
	weak := testConfig()
	weak.Sides[1].HP = 1
	over, _ := play(t, weak, begin(weak, 0), "attack", "attack", noLuck)
	cases := []struct {
		name string
		s    State
		a    [2]string
	}{
		{"CT 中", used, [2]string{"ct1", "wait"}},
		{"構成にない", fresh, [2]string{"zzz", "wait"}},
		{"番の側が空", fresh, [2]string{"wait", ""}},
		{"再行動を待つ間の相手", waiting, [2]string{"attack", "attack"}},
		{"再行動を選ばない", waiting, [2]string{"", ""}},
		{"決着の後", over, [2]string{"attack", "attack"}},
		{"決着の後の空", over, [2]string{"", ""}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ev, err := Resolve(cfg, c.s, c.a, &script{})
			eq(t, errors.Is(err, ErrAction), true)
			eq(t, len(ev), 0)
			eq(t, reflect.DeepEqual(got, c.s), true)
		})
	}
}

func TestInputStateUntouched(t *testing.T) {
	cfg := testConfig()
	s := begin(cfg, 0)
	s, _ = play(t, cfg, s, "up2", "ct1", noLuck)
	s, _ = play(t, cfg, s, "again", "up2", noLuck, 2999)
	before := s.clone()
	run := func() (State, []Event) {
		next, ev, err := Resolve(cfg, s, [2]string{"ct1", ""}, rand.New(rand.NewPCG(1, 2)))
		if err != nil {
			t.Fatal(err)
		}
		return next, ev
	}
	s1, e1 := run()
	s2, e2 := run()
	eq(t, reflect.DeepEqual(s, before), true)
	eq(t, reflect.DeepEqual(s1, s2), true)
	eq(t, reflect.DeepEqual(e1, e2), true)
}

func TestStateSurvivesJSON(t *testing.T) {
	cfg := testConfig()
	rng := rand.New(rand.NewPCG(3, 4))
	step := func(s State, rng Rand) State {
		var a [2]string
		for side := range a {
			if s.Awaiting[side] {
				u := Usable(cfg, &s, side)
				a[side] = u[rng.IntN(len(u))]
			}
		}
		next, _, err := Resolve(cfg, s, a, rng)
		if err != nil {
			t.Fatal(err)
		}
		return next
	}
	s := begin(cfg, 0)
	for s.Turn < 6 || s.Step == 1 { // 再行動を待つ途中で止める
		s = step(s, rng)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	r1, r2 := rand.New(rand.NewPCG(5, 6)), rand.New(rand.NewPCG(5, 6))
	for range 10 {
		s, back = step(s, r1), step(back, r2)
	}
	eq(t, reflect.DeepEqual(s, back), true)
}

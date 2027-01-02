package run

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
)

// enemyFight は、敵 id を側1に置いた戦闘。側0は何もしない。
func enemyFight(c *content.Catalog, id string) (*battle.Config, battle.State) {
	idle := battle.Spec{Attack: 1, MaxHP: 1_000_000, HP: 1_000_000, Skills: []battle.Skill{{ID: "wait", HitBP: 10000}}}
	cfg := &battle.Config{Rules: c.Rules.Battle, Sides: [2]battle.Spec{idle, enemySpec(c, content.Encounter{Enemy: id, HP: 10000, Attack: 100})}}
	s, _ := battle.Start(cfg, fixed(0))
	return cfg, s
}

func TestHabitSequence(t *testing.T) {
	c := loadCatalog(t)
	cases := []struct {
		enemy string
		from  int // この番号のターンから見る
		hpBP  int64
		want  []string
	}{
		{"zako1", 1, 10000, []string{"dash", "attack", "dash"}},
		{"zako2", 1, 10000, []string{"brace", "slam", "attack", "brace", "slam"}},
		{"zako3", 1, 10000, []string{"set_guard", "strike_back", "set_guard"}},
		{"zako6", 1, 10000, []string{"flurry", "flurry"}},
		{"strong", 4, 10000, []string{"attack", "rampage", "attack"}},
		{"boss", 1, 10000, []string{"stomp", "big_swing", "attack", "stomp"}},
	}
	for _, tc := range cases {
		t.Run(tc.enemy, func(t *testing.T) {
			cfg, s := enemyFight(c, tc.enemy)
			habit := c.Enemies[tc.enemy].Habit
			var got []string
			for s.Turn < tc.from+len(tc.want) {
				id := Choose(cfg, &s, 1, habit, c.Rules.HabitBP, fixed(0))
				if s.Turn >= tc.from {
					got = append(got, id)
				}
				var err error
				// 9999: 運も再行動も外れる。90% の命中は外れるが、CT は進む
				if s, _, err = battle.Resolve(cfg, s, [2]string{"wait", id}, fixed(9999)); err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHabitConditions(t *testing.T) {
	c := loadCatalog(t)
	weakened := []battle.Buff{{Kind: battle.DefDown, Slot: battle.Might, Count: 1, Turns: 3}}
	cases := []struct {
		name, enemy string
		hp          int64
		foe         []battle.Buff
		want        string
	}{
		{"ザコ4 51%", "zako4", 5100, nil, "attack"},
		{"ザコ4 50%", "zako4", 5000, nil, "bite"},
		{"ザコ5 低下なし", "zako5", 10000, nil, "tangle"},
		{"ザコ5 低下あり", "zako5", 10000, weakened, "follow_up"},
		{"大ボス 61%", "boss", 6100, nil, "stomp"},
		{"大ボス 60%", "boss", 6000, nil, "tangle"},
		{"大ボス 60% 低下あり", "boss", 6000, weakened, "follow_up"},
		{"大ボス 30%", "boss", 3000, nil, "rage"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, s := enemyFight(c, tc.enemy)
			s.Sides[1].HP, s.Sides[0].Buffs = tc.hp, tc.foe
			eq(t, Choose(cfg, &s, 1, c.Enemies[tc.enemy].Habit, c.Rules.HabitBP, fixed(0)), tc.want)
		})
	}
}

func TestHabitDeviates(t *testing.T) {
	c := loadCatalog(t)
	cfg, s := enemyFight(c, "boss")
	rng := rand.New(rand.NewPCG(1, 1))
	n := map[string]int{}
	for range 10000 {
		n[Choose(cfg, &s, 1, c.Enemies["boss"].Habit, c.Rules.HabitBP, rng)]++
	}
	if n["stomp"] < 7800 || n["stomp"] > 8200 {
		t.Errorf("癖を守った回数 %d", n["stomp"])
	}
	for _, id := range []string{"attack", "big_swing", "tangle", "follow_up", "rage"} {
		if n[id] < 300 || n[id] > 500 {
			t.Errorf("%s を選んだ回数 %d", id, n[id])
		}
	}
}

func TestHabitWithNoAlternative(t *testing.T) {
	c := loadCatalog(t)
	cfg, s := enemyFight(c, "zako1")
	s.Sides[1].Locked["dash"] = 1
	eq(t, Choose(cfg, &s, 1, c.Enemies["zako1"].Habit, c.Rules.HabitBP, fixed(9999)), "attack")
}

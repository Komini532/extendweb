package content

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

const realDir = "../../../content"

func TestLoadRealContent(t *testing.T) {
	c, err := Load(os.DirFS(realDir))
	if err != nil {
		t.Fatal(err)
	}
	eq(t, len(c.Skills), 26)
	eq(t, len(c.Enemies), 8)
	eq(t, len(c.Venues), 5)
	eq(t, c.Tables["high"]["mythic"], 4)
	eq(t, c.Venues["meadow"].Last.HP, 10000)
	eq(t, len(c.Equipment), 8)
	eq(t, len(c.Buffs), 8)
	eq(t, len(c.Auras), 16)
	eq(t, len(c.Rules.Level.Need), 29)
	eq(t, c.Rules.Level.Need[28], 8410)
	eq(t, c.Rules.Battle.StackBP, 5000)
	eq(t, c.Rules.HabitBP, 8000)
	eq(t, c.Skills["overdrive"].PowerBP, 20000)
	eq(t, c.Skills["overdrive"].CT, 5)
	eq(t, c.Skills["overdrive"].ICT, 4)
	eq(t, c.Skills["overdrive"].Tag, "attack")
	eq(t, c.Skills["hammer_fall"].HitBP, 7000)
	eq(t, c.Rules.Battle.Favorable["charge"], true)
	eq(t, c.Rules.Battle.Favorable["def_down"], false)
}

// broken は、本物の定義ファイルの一部を置き換えた一式を作る。置き換える前の文字列は必ず1回以上現れること。
func broken(t *testing.T, edits ...[3]string) fs.FS {
	t.Helper()
	out := fstest.MapFS{}
	entries, err := os.ReadDir(realDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(realDir + "/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = &fstest.MapFile{Data: b}
	}
	for _, ed := range edits {
		src := string(out[ed[0]].Data)
		if !strings.Contains(src, ed[1]) {
			t.Fatalf("%s に %q がない", ed[0], ed[1])
		}
		out[ed[0]].Data = []byte(strings.Replace(src, ed[1], ed[2], 1))
	}
	return out
}

func TestLoadReportsPlace(t *testing.T) {
	sk := "skills.toml"
	cases := []struct {
		name  string
		edits [][3]string
		want  []string
	}{
		{"IDの重複", [][3]string{{sk, `id = "rising"`, `id = "attack"`}}, []string{sk, "attack", "重複"}},
		{"空のID", [][3]string{{sk, `id = "rising"`, `id = ""`}}, []string{sk, "ID"}},
		{"知らない欄", [][3]string{{sk, "power_bp = 10000", "powr_bp = 10000"}}, []string{sk, "powr_bp"}},
		{"型の誤り", [][3]string{{sk, "power_bp = 10000", `power_bp = "a"`}}, []string{sk, "9 行目"}},
		{"命中の範囲", [][3]string{{sk, "hit_bp = 7000", "hit_bp = 10001"}}, []string{sk, "hammer_fall", "hit_bp"}},
		{"負の威力", [][3]string{{sk, "power_bp = 14000", "power_bp = -1"}}, []string{sk, "hammer_fall", "power_bp"}},
		{"知らないバフ", [][3]string{{sk, `kind = "atk_up"`, `kind = "atk_upp"`}}, []string{sk, "rising", "atk_upp"}},
		{"条件の中の知らないバフ", [][3]string{{sk, `self_has = "charge"`, `self_has = "chage"`}}, []string{sk, "afterglow", "chage"}},
		{"知らない時期", [][3]string{{sk, `at = "after_action"`, `at = "after"`}}, []string{sk, "rising", `"after"`}},
		{"働かない時期", [][3]string{{sk, `at = "after_action", do = "dispel"`, `at = "turn_end", do = "dispel"`}}, []string{sk, "overdrive", "turn_end"}},
		{"知らない働き", [][3]string{{sk, `do = "dispel"`, `do = "dispell"`}}, []string{sk, "overdrive", "dispell"}},
		{"装備に書けない働き", [][3]string{{"equipment.toml", `do = "lose_hp"`, `do = "lifesteal"`}}, []string{"equipment.toml", "wallet", "lifesteal"}},
		{"知らないタグ", [][3]string{{sk, `tag = "guard"`, `tag = "gard"`}}, []string{sk, "shield", "gard"}},
		{"期間のない付与", [][3]string{{sk, "count = 1, turns = 2", "count = 1"}}, []string{sk, "rising", "turns"}},
		{"期間が2つある付与", [][3]string{{sk, "count = 1, turns = 2", "count = 1, turns = 2, instant = true"}}, []string{sk, "rising", "turns"}},
		{"個数のない付与", [][3]string{{sk, "count = 1, turns = 2", "turns = 2"}}, []string{sk, "rising", "count"}},
		{"ターンの余り", [][3]string{{"equipment.toml", "turn_rem = [1, 2]", "turn_rem = [1, 3]"}}, []string{"equipment.toml", "watch", "turn_rem"}},
		{"知らないレアリティ", [][3]string{{"auras.toml", `rarity = "rare"`, `rarity = "rear"`}}, []string{"auras.toml", "poppy", "rear"}},
		{"オーラの Lv の数", [][3]string{{"auras.toml", "[[aura.levels]]\ntext = \"オーラの確率発生効果の発動率を100%にする\"\neffects = [{ at = \"passive\", do = \"reroll\", always = true }]\n", ""}}, []string{"auras.toml", "clover", "levels"}},
		{"オーラの効果の誤り", [][3]string{{"auras.toml", "hp_max_bp = 1500", "hp_max_bp = 15000"}}, []string{"auras.toml", "Lv2", "fleabane", "hp_max_bp"}},
		{"敵の知らない装備", [][3]string{{"enemies.toml", `gear = ["bell"]`, `gear = ["bel"]`}}, []string{"enemies.toml", "zako5", `"bel"`}},
		{"敵の知らないスキル", [][3]string{{"enemies.toml", `"tangle", "follow_up"]`, `"tangle", "follow"]`}}, []string{"enemies.toml", "zako5", `"follow"`}},
		{"癖が持っていないスキル", [][3]string{{"enemies.toml", `habit = [{ skill = "flurry" }]`, `habit = [{ skill = "rage" }]`}}, []string{"enemies.toml", "zako6", "rage"}},
		{"癖の最後に条件がある", [][3]string{{"enemies.toml", `{ skill = "flurry" }`, `{ skill = "flurry", when = { turn_max = 3 } }`}}, []string{"enemies.toml", "zako6", "habit"}},
		{"敵の知らない格", [][3]string{{"enemies.toml", `rank = "boss"`, `rank = "bos"`}}, []string{"enemies.toml", "boss", `"bos"`}},
		{"舞台の知らない敵", [][3]string{{"venues.toml", `enemy = "zako6", hp = 1900`, `enemy = "zako7", hp = 1900`}}, []string{"venues.toml", "meadow", "zako7"}},
		{"舞台の知らないオーラ", [][3]string{{"venues.toml", `"bee", "daybreak",`, `"bee", "daybrake",`}}, []string{"venues.toml", "endless_queue", "daybrake"}},
		{"オーラが足りない", [][3]string{{"venues.toml", `"dandelion", "horsetail", "fleabane", "sunflower",`, `"sunflower",`}}, []string{"venues.toml", "endless_queue", "8 種"}},
		{"「?」が多すぎる", [][3]string{{"venues.toml", "events = 2", "events = 6"}}, []string{"venues.toml", "field_watch", "events"}},
		{"強敵の指定がない", [][3]string{{"venues.toml", "table = \"normal\"\nstrong = \"strong\"\nunlock_equipment = \"map\"", "table = \"normal\"\nunlock_equipment = \"map\""}}, []string{"venues.toml", "field_watch", "strong"}},
		{"知らない割合", [][3]string{{"venues.toml", `table = "high"`, `table = "hi"`}}, []string{"venues.toml", "three_bouts", `"hi"`}},
		{"知らない解放", [][3]string{{"venues.toml", `unlock_skill = "target"`, `unlock_skill = "targe"`}}, []string{"venues.toml", "field_watch", `"targe"`}},
		{"割合の知らないレアリティ", [][3]string{{"venues.toml", "mythic = 4", "mythc = 4"}}, []string{"venues.toml", "high", "mythc"}},
		{"敵の HP", [][3]string{{"venues.toml", "hp = 10000", "hp = 0"}}, []string{"venues.toml", "meadow", "hp"}},
		{"出来事の割合", [][3]string{{"rules.toml", "deal_cost_bp = 1500", "deal_cost_bp = 10000"}}, []string{"rules.toml", "events", "10000"}},
		{"通常攻撃がない", [][3]string{{sk, `id = "attack"`, `id = "atack"`}}, []string{sk, `"attack"`}},
		{"経験値の数", [][3]string{{"rules.toml", "cap = 30", "cap = 31"}}, []string{"rules.toml", "need"}},
		{"2つのファイル", [][3]string{{sk, "hit_bp = 7000", "hit_bp = 10001"}, {"rules.toml", "cap = 30", "cap = 31"}}, []string{sk, "rules.toml"}},
		{"読めないファイルが2つ", [][3]string{{sk, "power_bp = 10000", "power_bp = ="}, {"rules.toml", "cap = 30", "cap = ="}}, []string{sk, "rules.toml"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Load(broken(t, c.edits...))
			if err == nil {
				t.Fatal("誤りを見つけられなかった")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%q に %q が含まれない", err, w)
				}
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(fstest.MapFS{})
	if err == nil || !strings.Contains(err.Error(), "skills.toml") || !strings.Contains(err.Error(), "rules.toml") {
		t.Errorf("足りないファイルの名前が出ない: %v", err)
	}
}

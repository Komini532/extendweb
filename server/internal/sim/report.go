package sim

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/komini532/extendweb/server/internal/content"
	"github.com/komini532/extendweb/server/internal/number"
	"github.com/komini532/extendweb/server/internal/run"
)

// レポートで使う地域と、目安のレベル。
const (
	region      = "meadow"
	regionLevel = 10
)

type style struct {
	name   string
	player run.Player
	policy Policy
}

func build(name string, skills, gear []string) style {
	return style{name, run.Player{Skills: skills, Gear: gear}, Setup(skills, gear)}
}

var (
	naiveStyle  = style{name: "考えない", policy: Naive}
	chargeStyle = build("溜め型", []string{"charge", "deer_scare", "shield", "steal"}, []string{"watch", "wallet"})
	attackStyle = build("攻め型", []string{"rising", "guard_break", "overdrive", "shield"}, []string{"watch", "wallet"})
	guardStyle  = build("守り型", []string{"shield", "counter", "steal", "sanctuary"}, []string{"pot", "blanket"})

	pveStyles  = []style{naiveStyle, chargeStyle, attackStyle}
	duelStyles = []style{chargeStyle, attackStyle, guardStyle}
)

type reporter struct {
	*bufio.Writer
	c    *content.Catalog
	n    int
	seed uint64
}

// WriteReport は、数値を集計して Markdown で書き出す。n はセッションの回数の基準。
func WriteReport(w io.Writer, c *content.Catalog, n int, seed uint64) error {
	r := &reporter{bufio.NewWriter(w), c, n, seed}
	fmt.Fprintf(r, "# 段階1の測定\n\n`go run ./cmd/simulate -runs %d -seed %d` の出力。\n\n", n, seed)
	fmt.Fprintf(r, "- 考えない: 初めから使えるものから構成を無作為に選び、オーラ、出来事、行動も無作為に選ぶ\n")
	for _, s := range []style{chargeStyle, attackStyle, guardStyle} {
		fmt.Fprintf(r, "- %s: %s。決まった手順でお膳立てをする\n", s.name, r.names(s.player))
	}
	fmt.Fprintf(r, "- 自動で遊ぶ手順は単純で、人の工夫や読み合いは含まない\n\n")
	r.region()
	r.altar()
	r.stages()
	r.gear()
	r.duels()
	r.upsets()
	return r.Flush()
}

func (r *reporter) heading(title, goal string) {
	fmt.Fprintf(r, "## %s\n\n目標: %s\n\n", title, goal)
}

func (r *reporter) row(cells ...string) { fmt.Fprintf(r, "| %s |\n", strings.Join(cells, " | ")) }

func (r *reporter) header(cells ...string) {
	r.row(cells...)
	r.row(slices.Repeat([]string{"---"}, len(cells))...)
}

func (r *reporter) names(p run.Player) string {
	var s, g []string
	for _, id := range p.Skills {
		s = append(s, r.c.Skills[id].Name)
	}
	for _, id := range p.Gear {
		g = append(g, r.c.Equipment[id].Name)
	}
	return strings.Join(s, "・") + " ＋ " + strings.Join(g, "・")
}

// region は、地域1の一撃の大きさと踏破率。
func (r *reporter) region() {
	levels := []int{1, 3, 6, 8, 10, 12}
	results := map[int][][]Result{}
	for _, lv := range levels {
		for _, s := range pveStyles {
			results[lv] = append(results[lv], RunMany(r.c, region, lv, s.policy, r.n, r.seed))
		}
	}

	r.heading("一撃の大きさ（地域1、Lv.10）", "考えずに遊ぶと 1,000〜2,000 が御の字。お膳立てと稀な運が重なって 10,000")
	r.header("遊び方", "値", "回数", "p50", "p90", "p99", "p99.9", "最大", "10,000 以上")
	for i, s := range pveStyles {
		var best, shot []int64
		for _, x := range results[regionLevel][i] {
			best = append(best, x.Best)
			if x.Outcome == run.Cleared {
				shot = append(shot, x.Shot)
			}
		}
		r.sizes(s.name, "最高の一撃", best)
		r.sizes(s.name, "祭壇の一発", shot)
	}
	fmt.Fprintln(r)

	r.heading("踏破率（地域1）", "Lv.6 前後で祭壇が満ち、Lv.10 で安定して踏破できる")
	r.header("遊び方", "Lv.1", "Lv.3", "Lv.6", "Lv.8", "Lv.10", "Lv.12")
	for i, s := range pveStyles {
		cells := []string{s.name}
		for _, lv := range levels {
			cells = append(cells, rate(cleared(results[lv][i]), r.n))
		}
		r.row(cells...)
	}
	fmt.Fprintf(r, "\nLv.10 で負けた相手:\n\n")
	foes := []string{"zako1", "zako2", "zako3", "zako4", "zako5", "zako6", "strong", "boss"}
	r.header("遊び方", "ザコ1", "ザコ2", "ザコ3", "ザコ4", "ザコ5", "ザコ6", "強敵", "大ボス", "未決着")
	for i, s := range pveStyles {
		lost, undecided := map[string]int{}, 0
		for _, x := range results[regionLevel][i] {
			if x.Outcome == Undecided {
				undecided++
			} else {
				lost[x.LostTo]++
			}
		}
		cells := []string{s.name}
		for _, id := range foes {
			cells = append(cells, rate(lost[id], r.n))
		}
		r.row(append(cells, rate(undecided, r.n))...)
	}
	fmt.Fprintln(r)
}

func (r *reporter) sizes(name, what string, v []int64) {
	over := 0
	for _, x := range v {
		if x >= 10000 {
			over++
		}
	}
	r.row(name, what, comma(int64(len(v))), comma(permille(v, 500)), comma(permille(v, 900)), comma(permille(v, 990)),
		comma(permille(v, 999)), comma(permille(v, 1000)), rate(over, len(v)))
}

// altar は、Lv.1 から繰り返し挑み、祭壇が満ちるまでの回数。
func (r *reporter) altar() {
	const limit = 100
	people := max(r.n/10, 1)
	need := r.c.Venues[region].Altar
	r.heading("祭壇が満ちるまで", "地域1は Lv.6 前後で満ちる。装備を付けて、踏破3〜7回")
	r.header("遊び方", "人数", "踏破 p50", "踏破 p90", "挑戦 p50", "挑戦 p90", "Lv p50", "Lv p90", "届かず")
	for _, s := range pveStyles {
		type person struct{ clears, tries, level, total int64 }
		all := make([]person, people)
		parallel(people, func(i int) {
			rng := newRand(r.seed, uint64(i))
			p, exp := person{level: 1}, 0
			for p.tries < limit && p.total < need {
				x := session(r.c, region, int(p.level), s.policy, rng)
				p.tries++
				if x.Outcome == run.Cleared {
					p.clears++
				}
				exp += x.Exp
				p.total = number.Add(p.total, x.Shot)
				p.level = int64(run.LevelFor(r.c.Rules.Level, exp))
			}
			all[i] = p
		})
		var clears, tries, level []int64
		failed := 0
		for _, p := range all {
			if p.total < need {
				failed++
				continue
			}
			clears, tries, level = append(clears, p.clears), append(tries, p.tries), append(level, p.level)
		}
		cells := []string{s.name, comma(int64(people))}
		for _, v := range [][]int64{clears, tries, level} {
			cells = append(cells, comma(Percentile(v, 50)), comma(Percentile(v, 90)))
		}
		r.row(append(cells, rate(failed, people))...)
	}
	fmt.Fprintf(r, "\n届かず: %d 回挑戦しても満ちなかった人。回数と Lv には含めない。\n\n", limit)
}

func (r *reporter) stages() {
	r.heading("ステージの踏破率", "目安の Lv で、お膳立てをすれば安定してクリアできる")
	r.header("ステージ", "目安", "考えない", "溜め型", "攻め型", "最高の一撃 p50（溜め型）", "未決着（全体）")
	stages := slices.SortedFunc(maps.Values(r.c.Venues), func(a, b content.Venue) int {
		return cmp.Or(cmp.Compare(a.Level, b.Level), cmp.Compare(a.ID, b.ID))
	})
	for _, v := range stages {
		if v.Kind != content.KindStage {
			continue
		}
		cells := []string{v.Name, fmt.Sprintf("Lv.%d", v.Level)}
		undecided := 0
		var best []int64
		for _, s := range pveStyles {
			results := RunMany(r.c, v.ID, v.Level, s.policy, r.n, r.seed)
			cells = append(cells, rate(cleared(results), r.n))
			for _, x := range results {
				if x.Outcome == Undecided {
					undecided++
				}
				if s.name == chargeStyle.name {
					best = append(best, x.Best)
				}
			}
		}
		r.row(append(cells, comma(Percentile(best, 50)), rate(undecided, r.n*len(pveStyles)))...)
	}
	fmt.Fprintln(r)
}

func (r *reporter) gear() {
	r.heading("装備が働いた割合", "試算では次の割合で条件を満たすと仮定した")
	r.header("装備", "向き", "仮定", "道中", "対戦")
	for _, g := range []struct {
		id     string
		side   int // GearTally の向き
		assume string
	}{
		{"watch", 0, "67%"}, {"wallet", 0, "100%"}, {"bell", 0, "50%"}, {"die", 0, "50%"},
		{"map", 0, "道中 75%、対戦 42%"}, {"blanket", 1, "67%"}, {"pot", 1, "100%"}, {"scale", 1, "50%"},
	} {
		s := build("", chargeStyle.player.Skills, []string{g.id})
		var pve GearTally
		for _, x := range RunMany(r.c, region, regionLevel, s.policy, max(r.n/5, 1), r.seed) {
			pve.add(x.Gear)
		}
		pvp := Duel(r.c, s.player, chargeStyle.player, s.policy, chargeStyle.policy, max(r.n/5, 1), r.seed).Gear
		dir := []string{"攻撃", "防御"}[g.side]
		r.row(r.c.Equipment[g.id].Name, dir, g.assume, rate(pve.On[g.side], pve.Hits[g.side]), rate(pvp.On[g.side], pvp.Hits[g.side]))
	}
	fmt.Fprintf(r, "\n溜め型のスキルに、その装備だけを付けて測った。攻撃は自分の攻撃、防御は受けた攻撃のうち、装力が +2 以上だった割合。\n\n")
}

func (r *reporter) duels() {
	r.heading("対戦の長さ", "2〜3分で決着する")
	r.header("自分", "相手", "自分の勝率", "ターン p50", "ターン p90", "未決着")
	for i, a := range duelStyles {
		for _, b := range duelStyles[i:] {
			d := Duel(r.c, a.player, b.player, a.policy, b.policy, r.n, r.seed)
			turns := make([]int64, len(d.Turns))
			for j, t := range d.Turns {
				turns[j] = int64(t)
			}
			r.row(a.name, b.name, rate(d.Wins[0], r.n), comma(Percentile(turns, 50)), comma(Percentile(turns, 90)), rate(d.Undecided, r.n))
		}
	}
	fmt.Fprintf(r, "\n未決着: %d ターンで打ち切った対戦。\n\n", MaxTurns)
}

// upsets は、想定された不利な相手に勝てる構成を総当たりで探す。
func (r *reporter) upsets() {
	const finalists = 20
	rough, fine := max(r.n/125, 2), max(r.n*2/25, 10) // 5000 回なら 40 回と 400 回
	r.heading("想定された不利を覆せる構成", "どの想定タグにも、不利な相手に勝てる構成が少なくとも1つある")
	r.header("自分のタグ", "相手", "試した構成", "勝率 50% 以上", "最上位の勝率", "最上位の構成")
	for _, m := range []struct {
		name, tag string
		foe       style
	}{{"攻", "attack", guardStyle}, {"溜", "charge", attackStyle}, {"守", "guard", chargeStyle}} {
		builds := tagBuilds(r.c, m.tag)
		wins := func(p run.Player, n int, seed uint64) int {
			return Duel(r.c, p, m.foe.player, Setup(p.Skills, p.Gear), m.foe.policy, n, seed).Wins[0]
		}
		type scored struct{ index, wins int }
		all := make([]scored, len(builds))
		parallel(len(builds), func(i int) { all[i] = scored{i, wins(builds[i], rough, r.seed)} })
		best := func(a, b scored) int {
			return cmp.Or(cmp.Compare(b.wins, a.wins), cmp.Compare(a.index, b.index))
		}
		slices.SortFunc(all, best)
		top := all[:min(finalists, len(all))]
		// 粗い測定で選んだ偏りを避けるため、別の種で測り直す
		good := 0
		for i := range top {
			top[i].wins = wins(builds[top[i].index], fine, r.seed+1)
			if top[i].wins*2 >= fine {
				good++
			}
		}
		slices.SortFunc(top, best)
		r.row(m.name, m.foe.name, comma(int64(len(builds))), fmt.Sprintf("上位 %d のうち %d", len(top), good),
			rate(top[0].wins, fine), r.names(builds[top[0].index]))
	}
	fmt.Fprintf(r, "\n自分のタグのスキルを3つ以上含む構成と、装備2つの組み合わせをすべて %d 回ずつ戦わせ、上位 %d を %d 回ずつ測り直した。\n", rough, finalists, fine)
}

// tagBuilds は、tag のスキルを3つ以上含む構成と、装備2つの全組み合わせ。
func tagBuilds(c *content.Catalog, tag string) (builds []run.Player) {
	var skills []string
	for _, id := range slices.Sorted(maps.Keys(c.Skills)) {
		if id != content.AttackSkill && c.Skills[id].Tag != content.TagEnemy {
			skills = append(skills, id)
		}
	}
	gears := combinations(slices.Sorted(maps.Keys(c.Equipment)), run.GearSlots)
	for _, set := range combinations(skills, run.SkillSlots) {
		n := 0
		for _, id := range set {
			if c.Skills[id].Tag == tag {
				n++
			}
		}
		if n < 3 {
			continue
		}
		for _, g := range gears {
			builds = append(builds, run.Player{Skills: set, Gear: g})
		}
	}
	return builds
}

func combinations(from []string, k int) (out [][]string) {
	if k == 0 {
		return [][]string{nil}
	}
	for i := range from {
		for _, rest := range combinations(from[i+1:], k-1) {
			out = append(out, append([]string{from[i]}, rest...))
		}
	}
	return out
}

func cleared(results []Result) (n int) {
	for _, x := range results {
		if x.Outcome == run.Cleared {
			n++
		}
	}
	return n
}

// rate は割合を % で表す。表示だけなので小数を使う。
func rate(n, of int) string {
	if of == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(of))
}

func comma(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

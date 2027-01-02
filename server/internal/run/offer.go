package run

import (
	"slices"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
)

// 一度に並べる選択肢の数。
const choices = 3

// Offer は3択を抽選する。枠ごとにレアリティを決め、その中から等しい確率で選ぶ。
// Lv3 のオーラと、同じ3択にすでにあるオーラは出さない。
// 出せるオーラがないレアリティは初めから外す。引き直すのと同じ割合になる。
func Offer(c *content.Catalog, v content.Venue, table string, owned map[string]int, rng battle.Rand) []string {
	weights := c.Tables[table]
	var got []string
	for range choices {
		pool := map[string][]string{}
		total := 0
		for _, id := range v.Auras {
			if owned[id] >= content.MaxAuraLevel || slices.Contains(got, id) {
				continue
			}
			r := c.Auras[id].Rarity
			if len(pool[r]) == 0 {
				total += weights[r]
			}
			pool[r] = append(pool[r], id)
		}
		if total == 0 {
			break
		}
		n := rng.IntN(total)
		for _, r := range content.Rarities {
			if len(pool[r]) == 0 {
				continue
			}
			if n < weights[r] {
				got = append(got, pool[r][rng.IntN(len(pool[r]))])
				break
			}
			n -= weights[r]
		}
	}
	return got
}

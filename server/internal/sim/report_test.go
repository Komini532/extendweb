package sim

import (
	"bytes"
	"strings"
	"testing"
)

func TestReport(t *testing.T) {
	c := loadCatalog(t)
	var a, b bytes.Buffer
	for _, w := range []*bytes.Buffer{&a, &b} {
		if err := WriteReport(w, c, 20, 1); err != nil {
			t.Fatal(err)
		}
	}
	eq(t, a.String() == b.String(), true)
	got := a.String()
	at := 0
	for _, h := range []string{
		"## 一撃の大きさ（地域1、Lv.10）", "## 踏破率（地域1）", "## 祭壇が満ちるまで", "## ステージの踏破率",
		"## 装備が働いた割合", "## 対戦の長さ", "## 想定された不利を覆せる構成", "## 代表の型が使ったスキル",
	} {
		eq(t, strings.Count(got, h+"\n"), 1)
		i := strings.Index(got, h)
		if i < at {
			t.Errorf("見出し %q の順が違う", h)
		}
		at = i
	}
	for _, bad := range []string{"NaN", "%!", "Inf"} {
		if strings.Contains(got, bad) {
			t.Errorf("%q が含まれる", bad)
		}
	}
	// 表の列の数がそろっている
	lines := strings.Split(got, "\n")
	for i := 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "|") && strings.HasPrefix(lines[i-1], "|") {
			eq(t, strings.Count(lines[i], "|"), strings.Count(lines[i-1], "|"))
		}
	}
}

func TestComma(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 9007199254740991: "9,007,199,254,740,991"} {
		eq(t, comma(n), want)
	}
}

func TestTagBuilds(t *testing.T) {
	c := loadCatalog(t)
	builds := tagBuilds(c, "guard")
	// 守4つから4つ、または3つ+ほかの8種から1つ。装備は8種から2つ
	eq(t, len(builds), (1+4*8)*28)
	for _, p := range builds {
		n := 0
		for _, id := range p.Skills {
			if c.Skills[id].Tag == "guard" {
				n++
			}
		}
		eq(t, n >= 3, true)
	}
}

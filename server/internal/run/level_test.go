package run

import "testing"

func TestLevel(t *testing.T) {
	l := loadCatalog(t).Rules.Level
	for lv, want := range map[int]int64{1: 100, 10: 118, 20: 138, 30: 158} {
		eq(t, Base(l, lv), want)
		eq(t, MaxHP(l, lv), want*100)
	}
	for _, c := range [][2]int{{0, 1}, {9, 1}, {10, 2}, {160, 4}, {2849, 9}, {2850, 10}, {2880, 10}, {1_000_000_000, 30}} {
		eq(t, LevelFor(l, c[0]), c[1])
	}
}

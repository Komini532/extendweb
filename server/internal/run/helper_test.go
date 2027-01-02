package run

import (
	"os"
	"testing"

	"github.com/komini532/extendweb/server/internal/content"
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

// fixed は、いつも同じ値を返す乱数。範囲を超えるときは最大の値にする。
type fixed int

func (f fixed) IntN(n int) int { return min(int(f), n-1) }

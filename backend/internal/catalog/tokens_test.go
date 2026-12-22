package catalog

import (
	"reflect"
	"testing"
)

func TestTokens(t *testing.T) {
	got := Tokens("Bu’aan  hojii, “Mana” a ‘ishee’!")
	want := []string{"bu'aan", "hojii", "mana", "ishee"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Tokens = %q, want %q", got, want)
	}
}

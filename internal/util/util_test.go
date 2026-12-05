package util

import (
	"reflect"
	"testing"
)

func TestMod(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ n, m, want int }{{7, 5, 2}, {-1, 5, 4}, {-100, 100, 0}, {0, 3, 0}} {
		if got := Mod(c.n, c.m); got != c.want {
			t.Errorf("Mod(%d,%d)=%d want %d", c.n, c.m, got, c.want)
		}
	}
}

func TestDigits(t *testing.T) {
	t.Parallel()
	for in, want := range map[int]int{0: 1, 9: 1, 10: 2, -123: 3, 1000000: 7} {
		if got := Digits(in); got != want {
			t.Errorf("Digits(%d)=%d want %d", in, got, want)
		}
	}
}

func TestMustInt(t *testing.T) {
	t.Parallel()
	if MustInt(" 42\n") != 42 {
		t.Fatal("whitespace not trimmed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on bad input")
		}
	}()
	MustInt("abc")
}

func TestLinesAndInts(t *testing.T) {
	t.Parallel()
	if got := Lines("a\r\nb\n\n"); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("Lines = %q", got)
	}
	if got := Ints("1, 2\n3"); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("Ints = %v", got)
	}
	if got := Reverse("héllo"); got != "olléh" {
		t.Errorf("Reverse = %q", got)
	}
	if got := Paragraphs("a\nb\n\nc\n"); !reflect.DeepEqual(got, []string{"a\nb", "c"}) {
		t.Errorf("Paragraphs = %q", got)
	}
}

package aoc

import "testing"

func TestExecuteRecoversPanic(t *testing.T) {
	t.Parallel()
	r := Execute(Solution{Year: 1, Day: 1, Run: func(string) Answer { panic("boom") }}, "")
	if r.Err == "" || r.Part1 != "" {
		t.Fatalf("expected recovered error, got %+v", r)
	}
}

func TestExecuteAnswerAndTiming(t *testing.T) {
	t.Parallel()
	r := Execute(Solution{Run: func(in string) Answer { return Answer{Part1: in, Part2: "b"} }}, "a")
	if r.Err != "" || r.Part1 != "a" || r.Part2 != "b" || !r.Solved() {
		t.Fatalf("unexpected %+v", r)
	}
	if r.Duration <= 0 {
		t.Fatal("duration not recorded")
	}
}

func TestRegisterDuplicatePanics(t *testing.T) {
	Register(9999, 1, "x", func(string) Answer { return Answer{} })
	defer func() {
		if recover() == nil {
			t.Fatal("expected duplicate registration to panic")
		}
	}()
	Register(9999, 1, "y", func(string) Answer { return Answer{} })
}

package leaderboard

import (
	"slices"
	"testing"
)

func TestTheBoardKeepsEachNamesBestScore(t *testing.T) {
	b := New()

	for _, e := range []Entry{{"Ada", 40}, {"Linus", 90}, {"Ada", 70}, {"Ada", 55}} {
		b.Record(e)
	}

	if got, want := b.entries, []Entry{{"Linus", 90}, {"Ada", 70}}; !slices.Equal(got, want) {
		t.Fatalf("board = %v, want %v", got, want)
	}
}

func TestOnlyScoresBetterThanTheLastPlaceJoinAFullBoard(t *testing.T) {
	b := New()
	for i := range Size {
		b.Record(Entry{Name: string(rune('a' + i)), Mass: 100 + i})
	}

	if b.Record(Entry{Name: "low", Mass: 100}) {
		t.Fatal("a score tied with the last place made the board")
	}
	if !b.Record(Entry{Name: "high", Mass: 101}) {
		t.Fatal("a score above the last place didn't make the board")
	}

	if len(b.entries) != Size || slices.Contains(b.entries, Entry{"a", 100}) || !slices.Contains(b.entries, Entry{"high", 101}) {
		t.Fatalf("board = %v, want %d entries with the old last place gone", b.entries, Size)
	}
}

func TestAnonymousAndEmptyScoresStayOffTheBoard(t *testing.T) {
	b := New()

	if b.Record(Entry{"Anonymous gopher", 500}) || b.Record(Entry{"Ada", 0}) {
		t.Fatalf("board = %v, want it empty", b.entries)
	}
}

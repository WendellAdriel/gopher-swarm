package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheStatsReportTheArenaAndTheProcess(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SWARM_BOTS": "7"}))

	if err := client.Tick("arena-step"); err != nil {
		t.Fatal(err)
	}
	if err := client.Tick("arena-meter"); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/stats").
		AssertOK().
		AssertJSONPath("players", 0).
		AssertJSONPath("bots", 7).
		AssertJSONPathWhere("goroutines", func(n float64) bool { return n >= 7 }).
		AssertJSONPathWhere("rssBytes", func(n float64) bool { return n > 0 }).
		AssertJSONPathWhere("heapBytes", func(n float64) bool { return n > 0 }).
		AssertJSONCount("leaderboard", 7)
}

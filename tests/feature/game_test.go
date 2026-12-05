package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/leaderboard"
	"app/services"
	"app/tests"
)

func TestTheGamePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Game").
		AssertProp("socketPath", "/ws").
		AssertProp("world.size", 4000.0).
		AssertProp("world.tickRate", 20.0).
		AssertProp("world.viewBase", 800.0).
		AssertProp("world.viewPerRadius", 3.0)
}

func TestTheGamePageHasIconsAndASocialPreview(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertTitle("Gopher Swarm").
		AssertMeta("description", "An MMO browser arena where every gopher is a goroutine, running in one small Laravel for Go binary.").
		AssertMeta("og:image", "http://example.com/og.jpg").
		AssertMeta("twitter:card", "summary_large_image").
		AssertLink("icon", "/favicon.ico").
		AssertLink("apple-touch-icon", "/apple-touch-icon.png")
}

func TestTheLobbyShowsTheSavedHallOfFame(t *testing.T) {
	client := tests.New(t)

	for _, e := range []leaderboard.Entry{{Name: "Ada", Mass: 40}, {Name: "Linus", Mass: 90}, {Name: "Ada", Mass: 70}, {Name: "Ada", Mass: 30}} {
		if err := leaderboard.Save(client.Context(), e); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseHas("scores", db.Values{"name": "Ada", "mass": 70})
	client.Get("/").
		AssertOK().
		AssertProp("hallOfFame.0.name", "Linus").
		AssertProp("hallOfFame.0.mass", 90.0).
		AssertProp("hallOfFame.1.name", "Ada").
		AssertProp("hallOfFame.1.mass", 70.0)
}

func TestScoresFromThisProcessJoinTheSavedHallOfFame(t *testing.T) {
	client := tests.New(t)
	if err := leaderboard.Save(client.Context(), leaderboard.Entry{Name: "Linus", Mass: 90}); err != nil {
		t.Fatal(err)
	}

	services.From(client.Context()).Leaderboard.Record(leaderboard.Entry{Name: "Grace", Mass: 120})

	client.Get("/").
		AssertOK().
		AssertProp("hallOfFame.0.name", "Grace").
		AssertProp("hallOfFame.1.name", "Linus")
}

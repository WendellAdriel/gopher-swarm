package feature_test

import (
	"testing"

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

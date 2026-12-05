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

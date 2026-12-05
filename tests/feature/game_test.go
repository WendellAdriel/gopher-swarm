package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheGamePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Game").AssertProp("socketPath", "/ws")
}

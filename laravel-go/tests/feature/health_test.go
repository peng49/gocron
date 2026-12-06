package feature_test

import (
	"testing"

	"app/tests"
)

func TestHealthCheck(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}

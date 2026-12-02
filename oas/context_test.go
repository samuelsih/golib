package oas

import (
	"net/http/httptest"
	"testing"
)

func TestSetHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	c := Ctx[struct{}]{w: rec}

	c.SetHeader("X-String", "first")
	c.SetHeader("X-String", "hello")
	c.SetHeaderBool("X-Bool", true)
	c.SetHeaderBool("X-Bool-False", false)
	c.SetHeaderInt32("X-Int32", -42)
	c.SetHeaderInt64("X-Int64", 9876543210)

	want := map[string]string{
		"X-String":     "hello",
		"X-Bool":       "true",
		"X-Bool-False": "false",
		"X-Int32":      "-42",
		"X-Int64":      "9876543210",
	}

	for name, value := range want {
		if got := rec.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
}

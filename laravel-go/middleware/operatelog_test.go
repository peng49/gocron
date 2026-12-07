package middleware

import (
	"strings"
	"testing"
)

func TestFormPasswordsAreMasked(t *testing.T) {
	body, form := parseLogBody(
		"application/x-www-form-urlencoded",
		[]byte("username=admin&password=secret&bind_password=secret"),
	)

	if form["password"] != "********" || form["bind_password"] != "********" {
		t.Fatalf("form values were not masked: %#v", form)
	}
	if strings.Contains(body, "secret") {
		t.Fatalf("raw body leaked a password: %s", body)
	}
}

func TestNestedJSONPasswordsAreMasked(t *testing.T) {
	body, _ := parseLogBody(
		"application/json",
		[]byte(`{"username":"admin","nested":{"password":"secret"}}`),
	)

	if strings.Contains(body, "secret") {
		t.Fatalf("JSON body leaked a password: %s", body)
	}
	if !strings.Contains(body, "********") {
		t.Fatalf("JSON body was not masked: %s", body)
	}
}

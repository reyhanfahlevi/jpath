package jpath

import (
	"encoding/json"
	"testing"
)

func TestGetObjectFields(t *testing.T) {
	raw := []byte(`{"id":1,"name":"test","user":{"name":"nested"}}`)

	value := MustParse(raw).Get("id")
	if !value.Exists() {
		t.Fatalf("expected id to exist")
	}
	id, err := value.Int()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 1 {
		t.Fatalf("expected 1, got %d", id)
	}

	name, err := MustParse(raw).Get("name").String()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "test" {
		t.Fatalf("expected test, got %q", name)
	}

	nested, err := MustParse(raw).Get("user.name").String()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if nested != "nested" {
		t.Fatalf("expected nested, got %q", nested)
	}
}

func TestGetArrayFields(t *testing.T) {
	raw := []byte(`[{"id":1},{"id":2}]`)

	value := MustParse(raw).Get("[0].id")
	if !value.Exists() {
		t.Fatalf("expected index 0 to exist")
	}
	id0, err := value.Int()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id0 != 1 {
		t.Fatalf("expected 1, got %d", id0)
	}

	id1, err := MustParse(raw).Get("[1].id").Int()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id1 != 2 {
		t.Fatalf("expected 2, got %d", id1)
	}
}

func TestGetRaw(t *testing.T) {
	raw := []byte(`{"active":true}`)

	value, err := Get(raw, "active")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != true {
		t.Fatalf("expected true, got %#v", value)
	}
}

func TestGetNumberReturnsJSONNumber(t *testing.T) {
	raw := []byte(`{"id":42}`)

	value, err := Get(raw, "id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	num, ok := value.(json.Number)
	if !ok {
		t.Fatalf("expected json.Number, got %T", value)
	}
	if num.String() != "42" {
		t.Fatalf("expected 42, got %s", num.String())
	}
}

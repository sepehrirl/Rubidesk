package main

import "testing"

func TestValidPhone(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		valid bool
	}{
		{name: "international", phone: "+989123456789", valid: true},
		{name: "local", phone: "09123456789", valid: true},
		{name: "formatted", phone: "+49 151-23456789", valid: true},
		{name: "too short", phone: "12345", valid: false},
		{name: "letters", phone: "0912abc4567", valid: false},
		{name: "empty", phone: "", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validPhone(tt.phone); got != tt.valid {
				t.Fatalf("validPhone(%q) = %v, want %v", tt.phone, got, tt.valid)
			}
		})
	}
}

func TestValidObjectGUID(t *testing.T) {
	if !validObjectGUID("u0ExampleGUID") {
		t.Fatal("expected ordinary GUID to be accepted")
	}
	for _, value := range []string{"", "abc", "g0/../../etc", "g0bad\nheader"} {
		if validObjectGUID(value) {
			t.Fatalf("expected %q to be rejected", value)
		}
	}
}

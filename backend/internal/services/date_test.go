package services

import (
	"errors"
	"testing"
)

func TestNormalizeFlexibleDate(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
	}{
		{input: "2026-03-05", want: "2026-03-05"},
		{input: "05/03/2026", want: "2026-03-05"},
	} {
		got, err := normalizeFlexibleDate(test.input)
		if err != nil || got != test.want {
			t.Errorf("normalizeFlexibleDate(%q) = %q, %v; want %q", test.input, got, err, test.want)
		}
	}
	if _, err := normalizeFlexibleDate("05-03-2026"); !errors.Is(err, ErrValidation) {
		t.Fatalf("formato inválido deve ser erro de validação; obtido %v", err)
	}
}

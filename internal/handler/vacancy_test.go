package handler

import "testing"

func TestAtoiDefault(t *testing.T) {
	cases := []struct {
		in  string
		def int
		out int
	}{
		{"", 20, 20},
		{"5", 20, 5},
		{"abc", 20, 20},
		{"-3", 1, -3},
	}
	for _, c := range cases {
		if got := atoiDefault(c.in, c.def); got != c.out {
			t.Errorf("atoiDefault(%q, %d) = %d, want %d", c.in, c.def, got, c.out)
		}
	}
}

func TestUUIDValidation(t *testing.T) {
	valid := []string{
		"00000000-0000-0000-0000-000000000000",
		"ffa6e6f9-a885-4a9d-a73c-399a14e863fb",
	}
	invalid := []string{"", "not-a-uuid", "123", "ffa6e6f9a8854a9da73c399a14e863fb"}

	for _, s := range valid {
		if !uuidRe.MatchString(s) {
			t.Errorf("ожидали валидный uuid: %q", s)
		}
	}
	for _, s := range invalid {
		if uuidRe.MatchString(s) {
			t.Errorf("ожидали невалидный uuid: %q", s)
		}
	}
}

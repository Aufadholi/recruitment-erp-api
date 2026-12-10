package skill

import "testing"

func TestNormalizeSlug(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sederhana", input: "Go", want: "go"},
		{name: "titik dan huruf besar", input: "Next.js", want: "next-js"},
		{name: "spasi ganda", input: "  Machine   Learning  ", want: "machine-learning"},
		{name: "bahasa C++", input: "C++", want: "c-plus-plus"},
		{name: "bahasa C#", input: "C#", want: "c-sharp"},
		{name: "simbol garis miring", input: "UI/UX Design", want: "ui-ux-design"},
		{name: "hanya simbol", input: "!!!", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeSlug(tc.input); got != tc.want {
				t.Errorf("normalizeSlug(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

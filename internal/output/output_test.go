package output

import "testing"

// TestFormatLabel verifies AniList media format enums use proper capitalization.
func TestFormatLabel(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{format: "TV", want: "TV"},
		{format: "TV_SHORT", want: "TV Short"},
		{format: "MOVIE", want: "Movie"},
		{format: "SPECIAL", want: "Special"},
		{format: "OVA", want: "OVA"},
		{format: "ONA", want: "ONA"},
		{format: "MUSIC", want: "Music"},
		{format: "MANGA", want: "Manga"},
		{format: "NOVEL", want: "Novel"},
		{format: "ONE_SHOT", want: "One Shot"},
		{format: "", want: "—"},
		{format: "CUSTOM_FORMAT", want: "Custom Format"},
	}

	for _, tc := range tests {
		if got := formatLabel(tc.format); got != tc.want {
			t.Errorf("formatLabel(%q) = %q, want %q", tc.format, got, tc.want)
		}
	}
}

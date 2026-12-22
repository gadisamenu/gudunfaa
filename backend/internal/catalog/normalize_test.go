package catalog

import "testing"

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"  Bu’aa ":     "bu'aa",
		"BEEKAA":       "beekaa",
		"ga`aa":        "ga'aa",
		"nama  gaarii": "nama gaarii",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSearchKey(t *testing.T) {
	cases := map[string]string{
		"bu'aa":        "bua",
		"Bu’aa":        "bua",
		"beekaa":       "beka",
		"beka":         "beka",
		"dhugaa":       "dhuga",
		"nama  gaarii": "nama gari",
		"café":         "cafe",
		"100%_":        "100",
		"ሰላም":          "ሰላም",
	}
	for in, want := range cases {
		if got := SearchKey(in); got != want {
			t.Errorf("SearchKey(%q) = %q, want %q", in, got, want)
		}
	}
}

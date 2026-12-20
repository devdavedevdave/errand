package launchd

import (
	"strings"
	"testing"
)

// mustEncode calls Encode and stops the test if it returns an error.
func mustEncode(t *testing.T, p Plist) string {
	t.Helper()
	data, err := Encode(p)
	if err != nil {
		t.Fatalf("Encode returned error: %v", err)
	}
	return string(data)
}

func TestEncodeProducesXML(t *testing.T) {
	// One wrong format constant (e.g. AutomaticFormat) would silently give binary.
	got := mustEncode(t, Plist{Label: "com.errand.backup"})

	if !strings.HasPrefix(got, "<?xml") {
		t.Errorf("output doesn't start with <?xml, got %q", got[:min(len(got), 20)])
	}
	if !strings.Contains(got, "<string>com.errand.backup</string>") {
		t.Errorf("Label missing from output:\n%s", got)
	}
}

func TestEncodeCalendarPointers(t *testing.T) {
	// The pointer design checked at the very last step: nil (wildcard) must be
	// missing from the XML, a pointer to 0 (midnight) must be present.
	got := mustEncode(t, Plist{
		Label: "com.errand.backup",
		StartCalendarInterval: []CalendarInterval{
			{Hour: new(0), Minute: new(0)}, // Weekday, Day, Month nil
		},
	})

	for _, want := range []string{"<key>Hour</key>", "<key>Minute</key>", "<integer>0</integer>"} {
		if !strings.Contains(got, want) {
			t.Errorf("output is missing %s:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"<key>Weekday</key>", "<key>Day</key>", "<key>Month</key>"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("output contains %s, but it was nil:\n%s", unwanted, got)
		}
	}
}

func TestEncodeIsDeterministic(t *testing.T) {
	// Go iterates over maps in random order. If the library didn't sort map keys,
	// the same Plist could give different XML on every run, and golden-file tests
	// would fail at random.
	p := Plist{
		Label: "com.errand.backup",
		EnvironmentVariables: map[string]string{
			"PATH":   "/opt/homebrew/bin:/usr/bin:/bin",
			"LANG":   "en_US.UTF-8",
			"HOME":   "/Users/test",
			"EDITOR": "vim",
			"TZ":     "Europe/Berlin",
		},
	}

	first := mustEncode(t, p)
	for i := range 100 {
		if got := mustEncode(t, p); got != first {
			t.Fatalf("run %d produced different output than run 0:\nfirst:\n%s\nlater:\n%s", i+1, first, got)
		}
	}
}

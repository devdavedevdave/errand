package launchd

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"errand/internal/job"
)

func minimalJob() job.Job {
	return job.Job{
		ID:     "backup",
		Name:   "Backup",
		Script: job.Script{Shell: "/bin/zsh", Path: "/Users/me/scripts/backup.sh"},
	}
}

// testLogDir is a fixed log directory, so tests don't depend on the machine's $HOME.
const testLogDir = "/tmp/errand-test/logs"

// mustConvert calls Convert and stops the test if it returns an error.
// t.Helper() makes a failure point at the line in the test, not at this function.
func mustConvert(t *testing.T, j job.Job) Plist {
	t.Helper()
	p, err := Convert(j, testLogDir)
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}
	return p
}

func TestConvertLabel(t *testing.T) {
	got := mustConvert(t, minimalJob())

	wantLabel := "com.errand.backup"

	if got.Label != wantLabel {
		t.Errorf("Label = %q, want %q", got.Label, wantLabel)
	}
}

func TestConvertLogPaths(t *testing.T) {
	// One file per job: stdout and stderr go into the same <id>.log in logDir.
	got := mustConvert(t, minimalJob())

	want := "/tmp/errand-test/logs/backup.log"

	if got.StandardOutPath != want {
		t.Errorf("StandardOutPath = %q, want %q", got.StandardOutPath, want)
	}
	if got.StandardErrorPath != want {
		t.Errorf("StandardErrorPath = %q, want %q", got.StandardErrorPath, want)
	}
}

func TestBuildLogPath(t *testing.T) {
	// filepath.Join cleans the path, so a trailing slash on logDir doesn't
	// produce "//" in the plist.
	tests := []struct {
		name   string
		logDir string
		id     string
		want   string
	}{
		{"plain", "/tmp/logs", "backup", "/tmp/logs/backup.log"},
		{"trailing slash", "/tmp/logs/", "backup", "/tmp/logs/backup.log"},
		{"dotted id", "/tmp/logs", "pull.repos", "/tmp/logs/pull.repos.log"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildLogPath(tt.logDir, tt.id); got != tt.want {
				t.Errorf("buildLogPath(%q, %q) = %q, want %q", tt.logDir, tt.id, got, tt.want)
			}
		})
	}
}

func TestConvertProgramArguments(t *testing.T) {
	tests := []struct {
		name   string
		script job.Script
		want   []string
	}{
		{
			name:   "shell and path",
			script: job.Script{Shell: "/bin/zsh", Path: "/Users/me/backup.sh"},
			want:   []string{"/bin/zsh", "/Users/me/backup.sh"},
		},
		{
			name:   "shell, path and arguments",
			script: job.Script{Shell: "/bin/zsh", Path: "/Users/me/backup.sh", Arguments: "--verbose"},
			want:   []string{"/bin/zsh", "/Users/me/backup.sh", "--verbose"},
		},
		{
			// Empty strings must not end up in ProgramArguments: launchd would
			// try to run "" as a program, or pass "" to the script as an argument.
			name:   "no shell runs the script directly",
			script: job.Script{Path: "/Users/me/backup.sh"},
			want:   []string{"/Users/me/backup.sh"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := minimalJob()
			j.Script = tt.script

			got := mustConvert(t, j).ProgramArguments
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ProgramArguments = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConvertSimpleTriggers(t *testing.T) {
	tests := []struct {
		name     string
		triggers job.Triggers
		check    func(t *testing.T, p Plist)
	}{
		{
			name:     "login",
			triggers: job.Triggers{Login: true},
			check: func(t *testing.T, p Plist) {
				if !p.RunAtLoad {
					t.Error("RunAtLoad = false, want true")
				}
			},
		},
		{
			name:     "on mount",
			triggers: job.Triggers{OnMount: true},
			check: func(t *testing.T, p Plist) {
				if !p.StartOnMount {
					t.Error("StartOnMount = false, want true")
				}
			},
		},
		{
			name:     "interval",
			triggers: job.Triggers{Interval: 900},
			check: func(t *testing.T, p Plist) {
				if p.StartInterval != 900 {
					t.Errorf("StartInterval = %d, want 900", p.StartInterval)
				}
			},
		},
		{
			name:     "watch paths",
			triggers: job.Triggers{Watch: []string{"/Users/me/Desktop", "/Users/me/Downloads"}},
			check: func(t *testing.T, p Plist) {
				want := []string{"/Users/me/Desktop", "/Users/me/Downloads"}
				if !reflect.DeepEqual(p.WatchPaths, want) {
					t.Errorf("WatchPaths = %q, want %q", p.WatchPaths, want)
				}
			},
		},
		{
			name:     "queue directories",
			triggers: job.Triggers{Queue: []string{"/Users/me/Inbox"}},
			check: func(t *testing.T, p Plist) {
				want := []string{"/Users/me/Inbox"}
				if !reflect.DeepEqual(p.QueueDirectories, want) {
					t.Errorf("QueueDirectories = %q, want %q", p.QueueDirectories, want)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := minimalJob()
			j.Triggers = tt.triggers
			tt.check(t, mustConvert(t, j))
		})
	}
}

func TestConvertCalendar(t *testing.T) {
	tests := []struct {
		name     string
		calendar []job.CalendarTime
		want     []CalendarInterval
	}{
		{
			// The trap: Hour 0 is midnight, not "unset". If the pointer were
			// nil, launchd would read it as "every hour".
			name:     "midnight",
			calendar: []job.CalendarTime{{At: []string{"00:00"}}},
			want:     []CalendarInterval{{Hour: new(0), Minute: new(0)}},
		},
		{
			// No days = every day: exactly ONE dict with Weekday nil, not zero dicts.
			name:     "no days means every day",
			calendar: []job.CalendarTime{{At: []string{"04:30"}}},
			want:     []CalendarInterval{{Hour: new(4), Minute: new(30)}},
		},
		{
			// 30 minutes, 12 hours: catches hour and minute being swapped.
			name:     "hour and minute are not swapped",
			calendar: []job.CalendarTime{{At: []string{"12:30"}}},
			want:     []CalendarInterval{{Hour: new(12), Minute: new(30)}},
		},
		{
			name:     "every hour at quarter past",
			calendar: []job.CalendarTime{{At: []string{"*:15"}}},
			want:     []CalendarInterval{{Hour: nil, Minute: new(15)}},
		},
		{
			name:     "one day",
			calendar: []job.CalendarTime{{At: []string{"09:00"}, Days: []string{"mon"}}},
			want:     []CalendarInterval{{Hour: new(9), Minute: new(0), Weekday: new(1)}},
		},
		{
			name:     "sunday is 0",
			calendar: []job.CalendarTime{{At: []string{"20:00"}, Days: []string{"sun"}}},
			want:     []CalendarInterval{{Hour: new(20), Minute: new(0), Weekday: new(0)}},
		},
		{
			name:     "weekdays expands to mon-fri",
			calendar: []job.CalendarTime{{At: []string{"09:00"}, Days: []string{"weekdays"}}},
			want: []CalendarInterval{
				{Hour: new(9), Minute: new(0), Weekday: new(1)},
				{Hour: new(9), Minute: new(0), Weekday: new(2)},
				{Hour: new(9), Minute: new(0), Weekday: new(3)},
				{Hour: new(9), Minute: new(0), Weekday: new(4)},
				{Hour: new(9), Minute: new(0), Weekday: new(5)},
			},
		},
		{
			name:     "weekends expands to sat and sun",
			calendar: []job.CalendarTime{{At: []string{"10:00"}, Days: []string{"weekends"}}},
			want: []CalendarInterval{
				{Hour: new(10), Minute: new(0), Weekday: new(6)},
				{Hour: new(10), Minute: new(0), Weekday: new(0)},
			},
		},
		{
			// Every time × every day: 2 × 2 = 4 dicts.
			name:     "two times on two days",
			calendar: []job.CalendarTime{{At: []string{"12:30", "18:00"}, Days: []string{"mon", "fri"}}},
			want: []CalendarInterval{
				{Hour: new(12), Minute: new(30), Weekday: new(1)},
				{Hour: new(12), Minute: new(30), Weekday: new(5)},
				{Hour: new(18), Minute: new(0), Weekday: new(1)},
				{Hour: new(18), Minute: new(0), Weekday: new(5)},
			},
		},
		{
			// Two entries are added together, not combined.
			name: "two entries",
			calendar: []job.CalendarTime{
				{At: []string{"09:00"}, Days: []string{"mon"}},
				{At: []string{"10:00"}, Days: []string{"sat"}},
			},
			want: []CalendarInterval{
				{Hour: new(9), Minute: new(0), Weekday: new(1)},
				{Hour: new(10), Minute: new(0), Weekday: new(6)},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := minimalJob()
			j.Triggers.Calendar = tt.calendar

			got := mustConvert(t, j).StartCalendarInterval
			// reflect.DeepEqual follows pointers, so it compares the ints
			// they point to, not the addresses.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StartCalendarInterval = %s, want %s", formatCalendar(got), formatCalendar(tt.want))
			}
		})
	}
}

func TestConvertCalendarErrors(t *testing.T) {
	tests := []struct {
		name     string
		calendar []job.CalendarTime
	}{
		{name: "missing at", calendar: []job.CalendarTime{{Days: []string{"mon"}}}},
		{name: "hour too big", calendar: []job.CalendarTime{{At: []string{"24:00"}}}},
		{name: "minute too big", calendar: []job.CalendarTime{{At: []string{"12:60"}}}},
		{name: "no colon", calendar: []job.CalendarTime{{At: []string{"1230"}}}},
		{name: "not a number", calendar: []job.CalendarTime{{At: []string{"ab:cd"}}}},
		{name: "unknown day", calendar: []job.CalendarTime{{At: []string{"09:00"}, Days: []string{"monday"}}}},
		{
			// The second entry is broken: the error must not get lost after a good one.
			name: "error in second entry",
			calendar: []job.CalendarTime{
				{At: []string{"09:00"}},
				{At: []string{"9am"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := minimalJob()
			j.Triggers.Calendar = tt.calendar

			_, err := Convert(j, testLogDir)
			if err == nil {
				t.Fatal("Convert returned no error, want one")
			}
		})
	}
}

func TestConvertCalendarErrorMessage(t *testing.T) {
	// The user has to be able to find the mistake: which job, which entry, which value.
	j := minimalJob()
	j.Triggers.Calendar = []job.CalendarTime{
		{At: []string{"09:00"}},
		{At: []string{"9am"}},
	}

	_, err := Convert(j, testLogDir)
	if err == nil {
		t.Fatal("Convert returned no error, want one")
	}
	for _, want := range []string{`job "backup"`, "calendar entry 2", `"9am"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}

func TestParseTime(t *testing.T) {
	tests := []struct {
		in         string
		wantHour   *int
		wantMinute int
		wantErr    bool
	}{
		{in: "12:30", wantHour: new(12), wantMinute: 30},
		{in: "00:00", wantHour: new(0), wantMinute: 0},
		{in: "9:05", wantHour: new(9), wantMinute: 5},
		{in: "*:15", wantHour: nil, wantMinute: 15},
		{in: "23:59", wantHour: new(23), wantMinute: 59},
		{in: "", wantErr: true},
		{in: "24:00", wantErr: true},
		{in: "12:60", wantErr: true},
		{in: "-1:00", wantErr: true},
		{in: "1230", wantErr: true},
		{in: "ab:cd", wantErr: true},
		{in: "*:*", wantErr: true},
		{in: "12:30:00", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			hour, minute, err := parseTime(tt.in)

			if tt.wantErr {
				if err == nil {
					t.Errorf("parseTime(%q) returned no error, want one", tt.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseTime(%q) returned error: %v", tt.in, err)
			}
			if !reflect.DeepEqual(hour, tt.wantHour) || minute != tt.wantMinute {
				t.Errorf("parseTime(%q) = %s:%02d, want %s:%02d",
					tt.in, formatField(hour), minute, formatField(tt.wantHour), tt.wantMinute)
			}
		})
	}
}

func TestParseDays(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		want    []*int
		wantErr bool
	}{
		{name: "none means every day", in: nil, want: []*int{nil}},
		{name: "single day", in: []string{"wed"}, want: []*int{new(3)}},
		{name: "day and group mixed", in: []string{"mon", "weekends"}, want: []*int{new(1), new(6), new(0)}},
		{name: "unknown day", in: []string{"monday"}, wantErr: true},
		{name: "case sensitive", in: []string{"Mon"}, wantErr: true},
		{name: "unknown after valid", in: []string{"mon", "funday"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDays(tt.in)

			if tt.wantErr {
				if err == nil {
					t.Errorf("parseDays(%q) returned no error, want one", tt.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseDays(%q) returned error: %v", tt.in, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseDays(%q) = %s, want %s", tt.in, formatDays(got), formatDays(tt.want))
			}
		})
	}
}

func TestConvertEnv(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want map[string]string
	}{
		{
			name: "job env is passed through",
			env:  map[string]string{"PATH": "/opt/homebrew/bin:/usr/bin:/bin"},
			want: map[string]string{"PATH": "/opt/homebrew/bin:/usr/bin:/bin"},
		},
		{
			name: "no env",
			env:  nil,
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := minimalJob()
			j.Env = tt.env

			got := mustConvert(t, j).EnvironmentVariables
			if len(got) == 0 && len(tt.want) == 0 {
				return // nil and empty both mean "no env", which is fine
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("EnvironmentVariables = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvertGlobalEnv(t *testing.T) {
	// Cases to cover once Convert gets the global [env]:
	//   - only global env set      → it ends up in the plist
	//   - global and job env set   → both end up in the plist
	//   - same name in both        → the job's value wins
	t.Skip("Convert doesn't take the global [env] yet, see TODO.md")
}

func TestConvertMinimalJobHasNoTriggers(t *testing.T) {
	// A job with no triggers must not switch on any launchd trigger by accident.
	p := mustConvert(t, minimalJob())

	if p.RunAtLoad {
		t.Error("RunAtLoad = true, want false")
	}
	if p.StartOnMount {
		t.Error("StartOnMount = true, want false")
	}
	if p.StartInterval != 0 {
		t.Errorf("StartInterval = %d, want 0", p.StartInterval)
	}
	if len(p.StartCalendarInterval) != 0 {
		t.Errorf("StartCalendarInterval has %d entries, want none", len(p.StartCalendarInterval))
	}
	if len(p.WatchPaths) != 0 {
		t.Errorf("WatchPaths = %q, want none", p.WatchPaths)
	}
	if len(p.QueueDirectories) != 0 {
		t.Errorf("QueueDirectories = %q, want none", p.QueueDirectories)
	}
}

// formatCalendar prints the values behind the pointers, so a failing test
// shows "day 1 09:00" instead of memory addresses. nil prints as "*".
func formatCalendar(entries []CalendarInterval) string {
	s := "["
	for i, e := range entries {
		if i > 0 {
			s += ", "
		}
		s += "day " + formatField(e.Weekday) + " " + formatField(e.Hour) + ":" + formatField(e.Minute)
	}
	return s + "]"
}

func formatDays(days []*int) string {
	s := "["
	for i, d := range days {
		if i > 0 {
			s += " "
		}
		s += formatField(d)
	}
	return s + "]"
}

func formatField(n *int) string {
	if n == nil {
		return "*"
	}
	return fmt.Sprintf("%02d", *n)
}

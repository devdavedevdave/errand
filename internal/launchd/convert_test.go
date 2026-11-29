package launchd

import (
	"fmt"
	"reflect"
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

func TestConvertLabel(t *testing.T) {
	got := Convert(minimalJob())

	// Decision still open (see REVIEW.md): a prefix lets errand recognise its
	// own plists among all the others in ~/Library/LaunchAgents. Change the
	// expected value here if you decide on a different convention.
	want := "com.errand.backup"
	if got.Label != want {
		t.Errorf("Label = %q, want %q", got.Label, want)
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

			got := Convert(j).ProgramArguments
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
			tt.check(t, Convert(j))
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
			calendar: []job.CalendarTime{{Hour: 0, Minute: 0}},
			want:     []CalendarInterval{{Hour: new(0), Minute: new(0)}},
		},
		{
			name:     "half past four",
			calendar: []job.CalendarTime{{Hour: 4, Minute: 30}},
			want:     []CalendarInterval{{Hour: new(4), Minute: new(30)}},
		},
		{
			name:     "two times a day",
			calendar: []job.CalendarTime{{Hour: 9, Minute: 0}, {Hour: 17, Minute: 30}},
			want: []CalendarInterval{
				{Hour: new(9), Minute: new(0)},
				{Hour: new(17), Minute: new(30)},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := minimalJob()
			j.Triggers.Calendar = tt.calendar

			got := Convert(j).StartCalendarInterval
			// reflect.DeepEqual follows pointers, so it compares the ints
			// they point to, not the addresses.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StartCalendarInterval = %s, want %s", formatCalendar(got), formatCalendar(tt.want))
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

			got := Convert(j).EnvironmentVariables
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
	p := Convert(minimalJob())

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
// shows "04:30" instead of two memory addresses.
func formatCalendar(entries []CalendarInterval) string {
	s := "["
	for i, e := range entries {
		if i > 0 {
			s += " "
		}
		s += formatField(e.Hour) + ":" + formatField(e.Minute)
	}
	return s + "]"
}

func formatField(n *int) string {
	if n == nil {
		return "nil"
	}
	return fmt.Sprintf("%02d", *n)
}

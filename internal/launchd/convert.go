package launchd

import (
	"errand/internal/job"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// TODO: StandardOutputPath / StandardErrorPath needs to be chosen
// Something fixed, so I can properly show this in the UI.

const (
	prefix            = "com.errand."
	standardOutPath   = ""
	standardErrorPath = ""
)

func Convert(job job.Job) (Plist, error) {
	label := buildLabel(prefix, job.ID)
	programArguments := buildProgramArguments(job.Script)

	startCalendarInterval, err := buildCalendarInterval(job.Triggers.Calendar)
	if err != nil {
		return Plist{}, fmt.Errorf("job %q: %w", job.ID, err)
	}

	return Plist{
		Label:            label,
		ProgramArguments: programArguments,

		RunAtLoad:             job.Triggers.Login,
		StartInterval:         job.Triggers.Interval,
		StartCalendarInterval: startCalendarInterval,
		WatchPaths:            job.Triggers.Watch,
		QueueDirectories:      job.Triggers.Queue,
		StartOnMount:          job.Triggers.OnMount,
		StandardOutPath:       standardOutPath,
		StandardErrorPath:     standardErrorPath,
		EnvironmentVariables:  job.Env,
	}, nil
}

func buildLabel(prefix string, id string) string {
	return prefix + id
}

func buildCalendarInterval(entries []job.CalendarTime) ([]CalendarInterval, error) {
	var intervals []CalendarInterval

	for i, entry := range entries {
		if len(entry.At) == 0 {
			return nil, fmt.Errorf("calendar entry %d: at is missing", i+1)
		}

		weekdays, err := parseDays(entry.Days)
		if err != nil {
			return nil, fmt.Errorf("calendar entry %d: %w", i+1, err)
		}

		for _, at := range entry.At {
			hour, minute, err := parseTime(at)
			if err != nil {
				return nil, fmt.Errorf("calendar entry %d: %w", i+1, err)
			}

			for _, weekday := range weekdays {
				intervals = append(intervals, CalendarInterval{
					Hour:    hour,
					Minute:  &minute,
					Weekday: weekday,
				})
			}
		}
	}

	return intervals, nil
}

var weekdayNumbers = map[string]int{
	"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
}

var dayGroups = map[string][]string{
	"weekdays": {"mon", "tue", "wed", "thu", "fri"},
	"weekends": {"sat", "sun"},
}

func parseDays(days []string) ([]*int, error) {
	if len(days) == 0 {
		return []*int{nil}, nil
	}

	var weekdays []*int
	for _, day := range days {
		names := []string{day}
		if group, ok := dayGroups[day]; ok {
			names = group
		}

		for _, name := range names {
			n, ok := weekdayNumbers[name]
			if !ok {
				return nil, fmt.Errorf("day %q: want mon-sun, weekdays or weekends", day)
			}
			weekdays = append(weekdays, &n)
		}
	}

	return weekdays, nil
}

func parseTime(s string) (hour *int, minute int, err error) {
	h, m, found := strings.Cut(s, ":")
	if !found {
		return nil, 0, fmt.Errorf("time %q: want HH:MM or *:MM", s)
	}

	minute, err = strconv.Atoi(m)
	if err != nil || minute < 0 || minute > 59 {
		return nil, 0, fmt.Errorf("time %q: minute must be 00-59", s)
	}

	if h == "*" {
		return nil, minute, nil
	}

	hr, err := strconv.Atoi(h)
	if err != nil || hr < 0 || hr > 23 {
		return nil, 0, fmt.Errorf("time %q: hour must be 00-23 or *", s)
	}

	return &hr, minute, nil
}

func buildProgramArguments(script job.Script) []string {
	arguments := []string{
		script.Shell,
		script.Path,
		script.Arguments,
	}

	arguments = slices.DeleteFunc(arguments, func(s string) bool { return s == "" })
	return arguments
}

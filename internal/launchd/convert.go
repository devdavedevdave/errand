package launchd

import (
	"errand/internal/job"
	"slices"
)

// TODO: StandardOutputPath / StandardErrorPath needs to be chosen
// Something fixed, so I can properly show this in the UI.

const (
	prefix            = "com.errand."
	standardOutPath   = ""
	standardErrorPath = ""
)

func Convert(job job.Job) Plist {
	label := buildLabel(prefix, job.ID)
	startCalendarInterval := buildCalendarInterval(job.Triggers.Calendar)
	programArguments := buildProgramArguments(job.Script)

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
	}
}

func buildLabel(prefix string, id string) string {
	return prefix + id
}

func buildCalendarInterval(jobCalendarInterval []job.CalendarTime) []CalendarInterval {
	calendarInterval := []CalendarInterval{}

	for _, calendar := range jobCalendarInterval {
		calendarInterval = append(calendarInterval, CalendarInterval{
			Second:  &calendar.Second,
			Minute:  &calendar.Minute,
			Hour:    &calendar.Hour,
			Day:     &calendar.Day,
			Weekday: &calendar.Weekday,
			Month:   &calendar.Month,
		})
	}

	return calendarInterval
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

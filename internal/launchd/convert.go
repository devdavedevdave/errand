package launchd

import "errand/internal/job"

// TODO: StandardOutputPath / StandardErrorPath needs to be chosen
// Something fixed, so I can properly show this in the UI.
// Possible

func Convert(job job.Job) Plist {
	startCalendarInterval := []CalendarInterval{}

	programArguments := []string{
		job.Script.Shell,
		job.Script.Path,
		job.Script.Arguments,
	}

	return Plist{
		Label:            job.ID,
		ProgramArguments: programArguments,

		RunAtLoad:             job.Triggers.Login,
		StartInterval:         job.Triggers.Interval,
		StartCalendarInterval: startCalendarInterval,
		WatchPaths:            job.Triggers.Watch,
		QueueDirectories:      job.Triggers.Queue,
		StartOnMount:          job.Triggers.OnMount,
		StandardOutPath:       "",
		StandardErrorPath:     "",
		EnvironmentVariables:  job.Env,
	}

}

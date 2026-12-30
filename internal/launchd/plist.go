package launchd

type Plist struct {
	Label            string   `plist:"Label"`
	ProgramArguments []string `plist:"ProgramArguments"`

	RunAtLoad             bool               `plist:"RunAtLoad,omitempty"`
	StartInterval         int                `plist:"StartInterval,omitempty"`
	StartCalendarInterval []CalendarInterval `plist:"StartCalendarInterval,omitempty"`
	WatchPaths            []string           `plist:"WatchPaths,omitempty"`
	QueueDirectories      []string           `plist:"QueueDirectories,omitempty"`
	StartOnMount          bool               `plist:"StartOnMount,omitempty"`
	StandardOutPath       string             `plist:"StandardOutPath,omitempty"`
	StandardErrorPath     string             `plist:"StandardErrorPath,omitempty"`
	EnvironmentVariables  map[string]string  `plist:"EnvironmentVariables,omitempty"`
}

type CalendarInterval struct {
	Second  *int `plist:"Second,omitempty"`
	Minute  *int `plist:"Minute,omitempty"`
	Hour    *int `plist:"Hour,omitempty"`
	Day     *int `plist:"Day,omitempty"`
	Weekday *int `plist:"Weekday,omitempty"`
	Month   *int `plist:"Month,omitempty"`
}

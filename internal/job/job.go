package job

type Job struct {
	ID       string   `toml:"id"`
	Name     string   `toml:"name"`
	Script   Script   `toml:"script"`
	Triggers Triggers `toml:"triggers"`
	// Env holds environment variables for this job only. Entries override
	// the global [env] table with the same name.
	Env map[string]string `toml:"env"`
}

type Script struct {
	Path      string
	Shell     string
	Arguments string
}

type Triggers struct {
	Login    bool           `toml:"login"`    // RunAtLoad
	Calendar []CalendarTime `toml:"calendar"` // StartCalendarInterval
	Interval int            `toml:"interval"` // StartInterval, seconds
	Watch    []string       `toml:"watch"`    // WatchPaths
	Queue    []string       `toml:"queue"`    // QueueDirectories
	OnMount  bool           `toml:"on_mount"` // StartOnMount
}

type CalendarTime struct {
	Second  int `toml:"second"`
	Minute  int `toml:"minute"`
	Hour    int `toml:"hour"`
	Day     int `toml:"day"`
	Weekday int `toml:"weekday"`
	Month   int `toml:"month"`
}

func validate() {
	// todo: write validation for structs
}

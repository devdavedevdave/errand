package job

type Job struct {
	ID       string            `toml:"id"`
	Name     string            `toml:"name"`
	Script   Script            `toml:"script"`
	Triggers Triggers          `toml:"triggers"`
	Env      map[string]string `toml:"env"`
}

type Script struct {
	Path      string
	Shell     string
	Arguments string
}

type Triggers struct {
	Login    bool           `toml:"login"`
	Calendar []CalendarTime `toml:"calendar"`
	Interval int            `toml:"interval"`
	Watch    []string       `toml:"watch"`
	Queue    []string       `toml:"queue"`
	OnMount  bool           `toml:"on_mount"`
}

type CalendarTime struct {
	At   []string `toml:"at"`
	Days []string `toml:"days"`
}

func validate() {
	// todo: write validation for structs
}

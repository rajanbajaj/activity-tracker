package monitor

type MonitorState int

const (
	StateStopped MonitorState = iota
	StateRunning
	StatePaused
)

var stateName = map[MonitorState]string{
	StateStopped: "stop",
	StateRunning: "running",
	StatePaused:  "paused",
}

func (ss MonitorState) String() string {
	return stateName[ss]
}

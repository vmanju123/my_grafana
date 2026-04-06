package alerting

import (
	"html/template"
	"sync"
	"time"

	"github.com/grafana/grafana/pkg/components/null"
)

// Job holds state about when the alert rule should be evaluated.
type Job struct {
	Offset      int64
	OffsetWait  bool
	Delay       bool
	running     bool
	Rule        *Rule
	runningLock sync.Mutex // Lock for running property which is used in the Scheduler and AlertEngine execution
}

// GetRunning returns true if the job is running. A lock is taken and released on the Job to ensure atomicity.
func (j *Job) GetRunning() bool {
	defer j.runningLock.Unlock()
	j.runningLock.Lock()
	return j.running
}

// SetRunning sets the running property on the Job. A lock is taken and released on the Job to ensure atomicity.
func (j *Job) SetRunning(b bool) {
	j.runningLock.Lock()
	j.running = b
	j.runningLock.Unlock()
}

// ResultLogEntry represents log data for the alert evaluation.
type ResultLogEntry struct {
	Message string
	Data    interface{}
}

// EvalMatch represents the series violating the threshold.
type EvalMatch struct {
	Value        null.Float        `json:"value"`
	ValueE       string            `json:"value_string"`
	Annotation   string            `json:"annotation"`
	Metric       string            `json:"metric"`
	SupportM     template.HTML     `json:"support_metrics"`
	HasReminder  bool              `json:"has_reminder"`
	Tags         map[string]string `json:"tags"`
	Acknowledged bool
	NewStateDate time.Time
}

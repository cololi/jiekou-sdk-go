package jiekou

// TaskStatus is the lifecycle state of an asynchronous task as returned by
// the platform's task-result endpoint.
//
// See https://docs.jiekou.ai/docs/models/reference-get-async-task-result.
type TaskStatus string

// Documented task statuses.
const (
	TaskStatusQueued     TaskStatus = "TASK_STATUS_QUEUED"
	TaskStatusProcessing TaskStatus = "TASK_STATUS_PROCESSING"
	TaskStatusSucceeded  TaskStatus = "TASK_STATUS_SUCCEED"
	TaskStatusFailed     TaskStatus = "TASK_STATUS_FAILED"
)

// IsTerminal reports whether the status is final (no further transitions).
func (s TaskStatus) IsTerminal() bool {
	return s == TaskStatusSucceeded || s == TaskStatusFailed
}

// AsyncResponse is the standard response from any async endpoint. It carries
// only a task ID; clients should poll via the tasks subpackage.
type AsyncResponse struct {
	TaskID string `json:"task_id"`
}

// Image is a single image result returned by an async task.
type Image struct {
	URL    string `json:"image_url"`
	URLTTL int    `json:"image_url_ttl,omitempty"` // seconds, default 3600
	Type   string `json:"image_type,omitempty"`    // jpeg, png, webp
}

// Video is a single video result returned by an async task.
type Video struct {
	URL    string `json:"video_url"`
	URLTTL string `json:"video_url_ttl,omitempty"` // seconds (string per docs)
	Type   string `json:"video_type,omitempty"`    // mp4, gif
}

// Audio is a single audio result returned by an async task.
type Audio struct {
	URL      string         `json:"audio_url"`
	URLTTL   string         `json:"audio_url_ttl,omitempty"` // seconds (string per docs)
	Type     string         `json:"audio_type,omitempty"`    // wav
	Metadata *AudioMetadata `json:"audio_metadata,omitempty"`
}

// AudioMetadata describes timestamped text spans in the generated audio.
type AudioMetadata struct {
	Text      string  `json:"text,omitempty"`
	StartTime float64 `json:"start_time,omitempty"`
	EndTime   float64 `json:"end_time,omitempty"`
}

// TaskInfo is the per-task descriptor in a task-result payload.
type TaskInfo struct {
	TaskID          string     `json:"task_id"`
	Status          TaskStatus `json:"status"`
	Reason          string     `json:"reason,omitempty"`
	TaskType        string     `json:"task_type,omitempty"`
	ETA             float64    `json:"eta,omitempty"`              // seconds
	ProgressPercent float64    `json:"progress_percent,omitempty"` // 0-100
}

// DebugInfo is included in some task-result responses for diagnostics.
type DebugInfo struct {
	RequestInfo    string `json:"request_info,omitempty"`
	SubmitTimeMS   string `json:"submit_time_ms,omitempty"`
	ExecuteTimeMS  string `json:"execute_time_ms,omitempty"`
	CompleteTimeMS string `json:"complete_time_ms,omitempty"`
}

// Extra is the optional debugging envelope on async task results.
type Extra struct {
	Seed      string     `json:"seed,omitempty"`
	DebugInfo *DebugInfo `json:"debug_info,omitempty"`
}

// TaskResult is the unified payload returned by GET /v3/async/task-result.
// Depending on the task type, exactly one of Images / Videos / Audios is
// populated on success.
type TaskResult struct {
	Task   TaskInfo `json:"task"`
	Extra  *Extra   `json:"extra,omitempty"`
	Images []Image  `json:"images,omitempty"`
	Videos []Video  `json:"videos,omitempty"`
	Audios []Audio  `json:"audios,omitempty"`
}

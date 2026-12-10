package minisidekiq

import (
	"encoding/json"
	"time"
)

type Job struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Payload    json.RawMessage `json:"payload"`
	RetryCount int             `json:"retry_count"`
	EnqueuedAt time.Time       `json:"enqueued_at"`
}

// Job ko JSON bytes mein badlo (Redis mein daalne ke liye)
func (j *Job) Marshal() ([]byte, error) {
	return json.Marshal(j)
}

// JSON bytes se wapas Job banao (Redis se nikalne ke baad)
func UnmarshalJob(data []byte) (*Job, error) {
	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		return nil, err
	}
	return &j, nil
}
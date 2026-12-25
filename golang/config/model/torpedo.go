package model

import "encoding/json"

// Task represents a unit of work.
type Task struct {
	ID         int    `json:"id"`
	Payload    string `json:"payload"`
	RetryCount int    `json:"retry_count"`
	MaxRetries int    `json:"max_retries"`
	Priority   string `json:"priority"` // "high" or "low"
}

// Marshal converts Task to JSON.
func (t *Task) Marshal() (string, error) {
	data, err := json.Marshal(t)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Unmarshal converts JSON to Task.
func Unmarshal(data string) (*Task, error) {
	var t Task
	err := json.Unmarshal([]byte(data), &t)
	return &t, err
}

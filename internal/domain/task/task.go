package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID                int64      `json:"id"`
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	Status            Status     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	ScheduledDate     *time.Time `json:"scheduled_date,omitempty" db:"scheduled_date"`
	RecurrenceType    *string    `json:"recurrence_type,omitempty" db:"recurrence_type"`
	RecurrencePattern *string    `json:"recurrence_pattern,omitempty" db:"recurrence_pattern"`
	ParentTaskID      *int64     `json:"parent_task_id,omitempty" db:"parent_task_id"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

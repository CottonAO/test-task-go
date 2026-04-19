package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	Status            taskdomain.Status `json:"status"`
	ScheduledDate     *string           `json:"scheduled_date,omitempty"`
	RecurrenceType    *string           `json:"recurrence_type,omitempty"`
	RecurrencePattern *string           `json:"recurrence_pattern,omitempty"`
	RecurrenceLimit   *int              `json:"recurrence_limit,omitempty"`
}

type taskDTO struct {
	ID                int64             `json:"id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	Status            taskdomain.Status `json:"status"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	ScheduledDate     *string           `json:"scheduled_date,omitempty"` // ISO date YYYY-MM-DD
	RecurrenceType    *string           `json:"recurrence_type,omitempty"`
	RecurrencePattern *string           `json:"recurrence_pattern,omitempty"`
	ParentTaskID      *int64            `json:"parent_task_id,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:                task.ID,
		Title:             task.Title,
		Description:       task.Description,
		Status:            task.Status,
		CreatedAt:         task.CreatedAt,
		UpdatedAt:         task.UpdatedAt,
		RecurrenceType:    task.RecurrenceType,
		RecurrencePattern: task.RecurrencePattern,
		ParentTaskID:      task.ParentTaskID,
	}
	if task.ScheduledDate != nil {
		s := task.ScheduledDate.Format("2006-01-02")
		dto.ScheduledDate = &s
	}
	return dto
}

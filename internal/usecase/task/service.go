package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	// Определяем лимит генерации
	limit := 30 // значение по умолчанию
	if normalized.RecurrenceLimit != nil && *normalized.RecurrenceLimit > 0 {
		limit = *normalized.RecurrenceLimit
	}

	model := &taskdomain.Task{
		Title:             normalized.Title,
		Description:       normalized.Description,
		Status:            normalized.Status,
		ScheduledDate:     normalized.ScheduledDate,
		RecurrenceType:    normalized.RecurrenceType,
		RecurrencePattern: normalized.RecurrencePattern,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	// Генерируем дочерние задачи с указанным лимитом
	if err := s.generateChildTasks(ctx, created, limit); err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	// Получаем существующую задачу, чтобы проверить изменение периодичности
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Определяем лимит генерации
	limit := 30 // значение по умолчанию
	if normalized.RecurrenceLimit != nil && *normalized.RecurrenceLimit > 0 {
		limit = *normalized.RecurrenceLimit
	}

	model := &taskdomain.Task{
		ID:                id,
		Title:             normalized.Title,
		Description:       normalized.Description,
		Status:            normalized.Status,
		ScheduledDate:     normalized.ScheduledDate,
		RecurrenceType:    normalized.RecurrenceType,
		RecurrencePattern: normalized.RecurrencePattern,
		UpdatedAt:         s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	// Если изменились настройки повторения, удаляем будущие дочерние и генерируем новые
	recurrenceChanged := !recurrenceEqual(existing, model)
	if recurrenceChanged && model.RecurrenceType != nil && *model.RecurrenceType != "" {
		if err := s.repo.DeleteFutureChildren(ctx, id); err != nil {
			return nil, err
		}
		if err := s.generateChildTasks(ctx, updated, limit); err != nil {
			return nil, err
		}
	} else if recurrenceChanged && (model.RecurrenceType == nil || *model.RecurrenceType == "") {
		// Если периодичность убрали, удаляем будущие дочерние задачи
		if err := s.repo.DeleteFutureChildren(ctx, id); err != nil {
			return nil, err
		}
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) generateChildTasks(ctx context.Context, parent *taskdomain.Task, limit int) error {
	if parent.RecurrenceType == nil || *parent.RecurrenceType == "" {
		return nil
	}

	startDate := s.now().Truncate(24 * time.Hour)
	if parent.ScheduledDate != nil && parent.ScheduledDate.After(startDate) {
		startDate = *parent.ScheduledDate
	}

	dates, err := taskdomain.CalculateOccurrences(
		taskdomain.RecurrenceType(*parent.RecurrenceType),
		*parent.RecurrencePattern,
		startDate,
		limit,
	)
	if err != nil {
		return fmt.Errorf("%w: %v", taskdomain.ErrInvalidRecurrencePattern, err)
	}

	for _, date := range dates {
		child := &taskdomain.Task{
			Title:         parent.Title,
			Description:   parent.Description,
			Status:        taskdomain.StatusNew,
			CreatedAt:     s.now(),
			UpdatedAt:     s.now(),
			ScheduledDate: &date,
			ParentTaskID:  &parent.ID,
		}
		if _, err := s.repo.Create(ctx, child); err != nil {
			return err
		}
	}
	return nil
}

// recurrenceEqual сравнивает поля повторения двух задач
func recurrenceEqual(a, b *taskdomain.Task) bool {
	if a.RecurrenceType == nil && b.RecurrenceType == nil {
		return true
	}
	if a.RecurrenceType == nil || b.RecurrenceType == nil {
		return false
	}
	if *a.RecurrenceType != *b.RecurrenceType {
		return false
	}
	ap := ""
	if a.RecurrencePattern != nil {
		ap = *a.RecurrencePattern
	}
	bp := ""
	if b.RecurrencePattern != nil {
		bp = *b.RecurrencePattern
	}
	return ap == bp
}

// Валидация create input с новыми полями
func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}
	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}
	// Если задан тип повторения, паттерн обязателен
	if input.RecurrenceType != nil && *input.RecurrenceType != "" {
		if input.RecurrencePattern == nil || *input.RecurrencePattern == "" {
			return CreateInput{}, fmt.Errorf("%w: recurrence_pattern is required when recurrence_type is set", ErrInvalidInput)
		}
		// Валидация лимита
		if input.RecurrenceLimit != nil && *input.RecurrenceLimit <= 0 {
			return CreateInput{}, fmt.Errorf("%w: recurrence_limit must be positive", ErrInvalidInput)
		}
		// Проверка паттерна
		if _, err := taskdomain.CalculateOccurrences(
			taskdomain.RecurrenceType(*input.RecurrenceType),
			*input.RecurrencePattern,
			time.Now(),
			1,
		); err != nil {
			return CreateInput{}, fmt.Errorf("%w: %v", taskdomain.ErrInvalidRecurrencePattern, err)
		}
	}
	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}
	if input.RecurrenceType != nil && *input.RecurrenceType != "" {
		if input.RecurrencePattern == nil || *input.RecurrencePattern == "" {
			return UpdateInput{}, fmt.Errorf("%w: recurrence_pattern is required", ErrInvalidInput)
		}
		// Валидация лимита
		if input.RecurrenceLimit != nil && *input.RecurrenceLimit <= 0 {
			return UpdateInput{}, fmt.Errorf("%w: recurrence_limit must be positive", ErrInvalidInput)
		}
		if _, err := taskdomain.CalculateOccurrences(
			taskdomain.RecurrenceType(*input.RecurrenceType),
			*input.RecurrencePattern,
			time.Now(),
			1,
		); err != nil {
			return UpdateInput{}, fmt.Errorf("%w: %v", taskdomain.ErrInvalidRecurrencePattern, err)
		}
	}
	return input, nil
}

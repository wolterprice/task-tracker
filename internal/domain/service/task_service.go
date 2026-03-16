package service // сервисный слой

import (
	"context" // ctx
	"errors"  // errors.Is
	"strings" // TrimSpace

	"task-tracker/internal/domain/repository" // repo интерфейс + ошибки
	"task-tracker/internal/domain/types"      // модели
)

type TaskService struct { // сервис задач
	repo repository.TaskRepository // зависимость
}

func NewTaskService(repo repository.TaskRepository) *TaskService { // конструктор
	return &TaskService{repo: repo} // сохранить repo
}

func (s *TaskService) Version() string { return "0.1.0" } // версия

func (s *TaskService) Health(ctx context.Context) error { // healthcheck
	return s.repo.Ping(ctx) // ping хранилища
}

func (s *TaskService) Create(ctx context.Context, userID uint, title string) (*types.Task, error) { // создать задачу
	title = strings.TrimSpace(title) // чистим title
	if userID == 0 || title == "" {
		return nil, Validation(map[string]string{
			"user_id": "must be > 0",
			"title":   "required",
		})
	}

	task := &types.Task{ // собираем модель
		UserID: userID, // владелец
		Title:  title,  // заголовок
		Done:   false,  // дефолт
	}

	if err := s.repo.Create(ctx, task); err != nil {
		return nil, Internal(err)
	}
	return task, nil // вернуть созданную
}

func (s *TaskService) List(ctx context.Context, done *bool, limit, offset int) ([]types.Task, error) { // список задач
	// базовые правила для API
	if limit <= 0 { // дефолт
		limit = 20
	}
	if limit > 100 || offset < 0 {
		return nil, Validation(map[string]string{
			"limit":  "must be 1..100",
			"offset": "must be >= 0",
		})
	}
	tasks, err := s.repo.List(ctx, done, limit, offset)
	if err != nil {
		return nil, Internal(err)
	}
	return tasks, nil
}

func (s *TaskService) GetByID(ctx context.Context, id uint) (*types.Task, error) { // получить задачу
	if id == 0 {
		return nil, Validation(map[string]string{
			"id": "must be greater than 0",
		})
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NotFound(nil)
		}
		return nil, Internal(err)
	}
	return task, nil
}

func (s *TaskService) Update(ctx context.Context, id uint, title *string, done *bool) (*types.Task, error) { // PATCH задачи
	if id == 0 {
		return nil, Validation(map[string]string{
			"id": "must be greater than 0",
		})
	}

	if title == nil && done == nil {
		return nil, Validation(map[string]string{
			"request": "at least one field (title or done) must be provided",
		})
	}

	var cleanedTitle *string
	if title != nil {
		t := strings.TrimSpace(*title)
		if t == "" {
			return nil, Validation(map[string]string{
				"title": "cannot be empty if provided",
			})
		}
		cleanedTitle = &t
	}

	task, err := s.repo.Update(ctx, id, cleanedTitle, done)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NotFound(nil)
		}
		return nil, Internal(err)
	}

	return task, nil
}

func (s *TaskService) Delete(ctx context.Context, id uint) error { // удалить задачу
	if id == 0 {
		return Validation(map[string]string{
			"id": "must be greater than 0",
		})
	}

	err := s.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NotFound(nil)
		}
		return Internal(err)
	}

	return nil
}

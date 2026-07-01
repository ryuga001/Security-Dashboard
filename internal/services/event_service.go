package services

import (
	"server/internal/models"
	"server/internal/repository"
)

type EventService struct {
	repo *repository.EventRepository
}

func NewEventService(repo *repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) CreateEvent(e models.Event) error {
	return s.repo.InsertEvent(e)
}

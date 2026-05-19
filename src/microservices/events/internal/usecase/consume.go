package usecase

import (
	"context"

	"github.com/cinemaabyss/microservices/events/internal/port"
)

type ConsumeService struct {
	logger port.ConsumedEventLogger
}

func NewConsumeService(logger port.ConsumedEventLogger) *ConsumeService {
	return &ConsumeService{logger: logger}
}

func (s *ConsumeService) Process(ctx context.Context, msg port.ConsumedMessage) error {
	return s.logger.Log(ctx, msg)
}

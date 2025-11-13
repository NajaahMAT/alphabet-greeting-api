package service

import (
	"alphabet-greeting-api/internal/domain"
	"fmt"
	"strings"
)

// GreetingService defines the interface for greeting operations
type GreetingService interface {
	GenerateGreeting(name string) (*domain.GreetingResponse, error)
}

// greetingService implements GreetingService
type greetingService struct{}

// NewGreetingService creates a new instance of GreetingService
func NewGreetingService() GreetingService {
	return &greetingService{}
}

// GenerateGreeting validates the name and generates an appropriate greeting
func (s *greetingService) GenerateGreeting(name string) (*domain.GreetingResponse, error) {
	// Create a greeting request
	req := &domain.GreetingRequest{
		Name: name,
	}

	// Validate the request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Capitalize the first letter of the name for the greeting
	capitalizedName := strings.Title(strings.ToLower(name))

	// Generate the greeting message
	message := fmt.Sprintf("Hello %s", capitalizedName)

	return &domain.GreetingResponse{
		Message: message,
	}, nil
}

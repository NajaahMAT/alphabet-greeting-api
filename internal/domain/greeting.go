package domain

import (
	"errors"
	"strings"
	"unicode"
)

var (
	// ErrInvalidInput is returned when the name validation fails
	ErrInvalidInput = errors.New("Invalid Input")
	// ErrEmptyName is returned when the name parameter is missing or empty
	ErrEmptyName = errors.New("name parameter is required")
)

// GreetingRequest represents the input for greeting generation
type GreetingRequest struct {
	Name string
}

// GreetingResponse represents a successful greeting response
type GreetingResponse struct {
	Message string `json:"message"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// Validate checks if the name is valid and returns an error if not
func (g *GreetingRequest) Validate() error {
	// Check if name is empty
	if strings.TrimSpace(g.Name) == "" {
		return ErrEmptyName
	}

	// Get the first character
	firstChar := rune(strings.ToLower(g.Name)[0])

	// Check if it's a letter
	if !unicode.IsLetter(firstChar) {
		return ErrInvalidInput
	}

	// Check if the first letter is in the second half of the alphabet (n-z)
	if firstChar >= 'n' && firstChar <= 'z' {
		return ErrInvalidInput
	}

	return nil
}

// IsFirstHalfAlphabet checks if the first character is in A-M range
func IsFirstHalfAlphabet(name string) bool {
	if len(name) == 0 {
		return false
	}

	firstChar := rune(strings.ToLower(name)[0])
	return firstChar >= 'a' && firstChar <= 'm'
}

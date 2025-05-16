package entity

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// StatusResponse represents a generic status response
type StatusResponse struct {
	Message string
	Status  string
}

// ToProto converts a StatusResponse to a MessageStatusResponse proto message
func (sr *StatusResponse) ToProto() *base.MessageStatusResponse {
	if sr == nil {
		return nil
	}

	return &base.MessageStatusResponse{
		Message: sr.Message,
		Status:  sr.Status,
	}
}

// Success creates a success StatusResponse
func Success(message string) *StatusResponse {
	return &StatusResponse{
		Message: message,
		Status:  "success",
	}
}

// Error creates an error StatusResponse
func Error(message string) *StatusResponse {
	return &StatusResponse{
		Message: message,
		Status:  "error",
	}
}

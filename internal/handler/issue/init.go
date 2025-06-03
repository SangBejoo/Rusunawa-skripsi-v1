package issue

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	issueUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/issue"
)

// IssueHandler implements the IssueService
type IssueHandler struct {
	base.UnimplementedIssueServiceServer
	issueUsecase *issueUsecase.IssueUsecase
}

// NewIssueHandler creates a new issue handler
func NewIssueHandler(issueUsecase *issueUsecase.IssueUsecase) *IssueHandler {
	return &IssueHandler{
		issueUsecase: issueUsecase,
	}
}

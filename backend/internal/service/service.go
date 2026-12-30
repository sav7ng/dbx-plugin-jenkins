package service

import (
	"context"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

// Service orchestrates Jenkins Remote Access API calls for both the DBX
// workbench RPC layer and MCP tools.
type Service struct {
	client *jenkins.Client
}

func New(client *jenkins.Client) *Service {
	return &Service{client: client}
}

func (s *Service) Client() *jenkins.Client {
	return s.client
}

func (s *Service) Connect(ctx context.Context) (jenkins.ConnectionStatus, *jenkins.APIError) {
	return s.client.Connect(ctx)
}

func (s *Service) Status() jenkins.ConnectionStatus {
	return s.client.StatusSnapshot()
}

func (s *Service) Reconnect(ctx context.Context) (jenkins.ConnectionStatus, *jenkins.APIError) {
	return s.client.Connect(ctx)
}

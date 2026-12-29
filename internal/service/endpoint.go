package service

import (
	"context"
	"errors"

	"webhooklab/internal/model"
	"webhooklab/internal/repository"
)

// ErrInvalidEndpointID is returned when an endpoint ID is not a valid UUID.
var ErrInvalidEndpointID = errors.New("invalid endpoint id")

// EndpointService contains business logic for managing webhook endpoints.
type EndpointService struct {
	repo repository.EndpointRepository
}

// NewEndpointService constructs an EndpointService backed by repo.
func NewEndpointService(repo repository.EndpointRepository) *EndpointService {
	return &EndpointService{repo: repo}
}

func (s *EndpointService) Create(ctx context.Context, req model.CreateEndpointRequest) (model.CreateEndpointResponse, error) {
	ep, secret, err := model.NewEndpoint(req.Name, req.ExpiresAt)
	if err != nil {
		return model.CreateEndpointResponse{}, err
	}

	if err := s.repo.Create(ctx, ep); err != nil {
		return model.CreateEndpointResponse{}, err
	}

	return model.CreateEndpointResponse{
		Endpoint: ep,
		Secret:   secret,
	}, nil
}

func (s *EndpointService) List(ctx context.Context) ([]model.Endpoint, error) {
	return s.repo.List(ctx)
}

func (s *EndpointService) GetByID(ctx context.Context, id string) (model.Endpoint, error) {
	if !model.IsValidUUID(id) {
		return model.Endpoint{}, ErrInvalidEndpointID
	}
	return s.repo.GetByID(ctx, id)
}

func (s *EndpointService) Delete(ctx context.Context, id string) error {
	if !model.IsValidUUID(id) {
		return ErrInvalidEndpointID
	}
	return s.repo.Delete(ctx, id)
}

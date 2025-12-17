package engine

import (
	"car-management/models"
	"car-management/store"
	"context"
)

type EngineService struct {
	store store.EngineStoreInterface
}

func NewEngineServicestore(store store.EngineStoreInterface) *EngineService {
	return &EngineService{
		store: store,
	}
}

func (s *EngineService) GetEngineByID(ctx context.Context, id string) (*models.Engine, error) {
	engine, err := s.store.EngineById(ctx, id)
	if err != nil {
		return nil, err
	}
	return &engine, nil
}

func (s *EngineService) CreateEngine(ctx context.Context, enginReq *models.EngineRequest) (*models.Engine, error) {
	if err := models.ValidateEngineRequest(*enginReq); err != nil {
		return nil, err
	}
	createdEngine, err := s.store.EngineCreated(ctx, enginReq)

	if err != nil {
		return nil, err
	}
	return &createdEngine, nil
}

func (s *EngineService) EngineUpdated(ctx context.Context, id string, enginReq *models.EngineRequest) (*models.Engine, error) {
	if err := models.ValidateEngineRequest(*enginReq); err != nil {
		return nil, err
	}

	updatedEngine, err := s.store.EngineUpdated(ctx, id, enginReq)

	if err != nil {
		return nil, err
	}

	return &updatedEngine, err
}

func (s *EngineService) DeleteEngine(ctx context.Context, id string) (*models.Engine, error){
	deletedEngine, err := s.store.EngineDeleted(ctx, id)

	if err != nil{
		return nil, err
	}
	return &deletedEngine, nil
}

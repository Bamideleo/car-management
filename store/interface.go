package store

import (
	"car-management/models"
	"context"
)

type CarStoreInterface interface {
	GetCarById(ctx context.Context, id string) (models.Car, error)
	GetCarByBrand(ctx context.Context, brand string, isEngine bool) ([]models.Car, error)
	CreateCar(ctx context.Context, carReq *models.CarRequest) (models.Car, error)
	UpdateCar(ctx context.Context, id string, carReq *models.CarRequest) (models.Car, error)
	DeleteCar(ctx context.Context, id string) (models.Car, error)
}



type EngineStoreInterface interface{
	EngineById(ctx context.Context, id string) (models.Engine, error)
	EngineCreated(ctx context.Context, engineReq *models.EngineRequest) (models.Engine, error)
	EngineUpdated(ctx context.Context, id string, engineReq *models.EngineRequest) (models.Engine, error)
	EngineDeleted(ctx context.Context, id string) (models.Engine, error)
}
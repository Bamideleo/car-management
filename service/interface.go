package service

import (
	"car-management/models"
	"context"
)

type CarServiceInterface interface {
	GetCarByID(ctx context.Context, id string) (*models.Car, error)
	GetCarByBrand(ctx context.Context, brand string, isEngine bool) ([]models.Car, error)
	CreateCar(ctx context.Context, carReq *models.CarRequest) (*models.Car, error)
	UpdateCar(ctx context.Context, id string, carReq *models.CarRequest) (*models.Car, error)
	DeleteCar(ctx context.Context, id string) (*models.Car, error)
}

type EngineServiceInterface interface{
GetEngineByID(ctx context.Context, id string) (*models.Engine, error)
CreateEngine(ctx context.Context, enginReq *models.EngineRequest) (*models.Engine, error)
EngineUpdated(ctx context.Context, id string, enginReq *models.EngineRequest) (*models.Engine, error)
DeleteEngine(ctx context.Context, id string) (*models.Engine, error)
}
package repository

import (
	"subscription-service/internal/domain/dto"
	"subscription-service/internal/domain/repository"

	"gorm.io/gorm"
)

type subscriptionsRepo struct {
	DB *gorm.DB
}

func NewSubscriptionsRepo(db *gorm.DB) repository.SubscriptionsRepo {
	return &subscriptionsRepo{
		DB: db,
	}
}

func (s subscriptionsRepo) Add(request dto.Subscription) error {
	//TODO implement me
	panic("implement me")
}

func (s subscriptionsRepo) GetByUserID(userID string) (*dto.Subscription, error) {
	//TODO implement me
	panic("implement me")
}

func (s subscriptionsRepo) GetList() ([]dto.Subscription, error) {
	//TODO implement me
	panic("implement me")
}

func (s subscriptionsRepo) Update(subscription dto.Subscription) (*dto.Subscription, error) {
	//TODO implement me
	panic("implement me")
}

func (s subscriptionsRepo) DeleteByUserID(userID string) error {
	//TODO implement me
	panic("implement me")
}

package repository

import "subscription-service/internal/domain/dto"

type SubscriptionsRepo interface {
	Add(request dto.Subscription) error
	GetByUserID(userID string) (*dto.Subscription, error)
	GetList() ([]dto.Subscription, error)
	Update(subscription dto.Subscription) (*dto.Subscription, error)
	DeleteByUserID(userID string) error
}

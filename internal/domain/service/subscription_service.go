package service

import (
	"subscription-service/internal/domain/dto"
	"subscription-service/internal/domain/repository"
)

type SubscriptionService interface {
	Add(request dto.Subscription) error
	GetByUserID(userID string) (*dto.Subscription, error)
	GetList() ([]dto.Subscription, error)
	Update(subscription dto.Subscription) (*dto.Subscription, error)
	DeleteByUserID(userID string) error
}

type subscriptionService struct {
	repo repository.SubscriptionsRepo
}

func NewSubscriptionService(repo repository.SubscriptionsRepo) SubscriptionService {
	return &subscriptionService{
		repo: repo,
	}
}

func (s *subscriptionService) Add(request dto.Subscription) error {
	return s.repo.Add(request)
}

func (s *subscriptionService) GetByUserID(userID string) (*dto.Subscription, error) {
	return s.repo.GetByUserID(userID)
}

func (s *subscriptionService) GetList() ([]dto.Subscription, error) {
	return s.repo.GetList()
}

func (s *subscriptionService) Update(subscription dto.Subscription) (*dto.Subscription, error) {
	return s.repo.Update(subscription)
}

func (s *subscriptionService) DeleteByUserID(userID string) error {
	return s.repo.DeleteByUserID(userID)
}

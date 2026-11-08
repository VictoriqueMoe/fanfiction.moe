package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	SubscriptionRepository interface {
		dao.SubscriptionDAO
	}

	subscriptionRepository struct {
		dao.SubscriptionDAO
	}
)

func NewSubscriptionRepo(d dao.SubscriptionDAO) SubscriptionRepository {
	return &subscriptionRepository{SubscriptionDAO: d}
}

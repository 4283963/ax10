package service

import (
	"ordering-system/model"
	"ordering-system/repository"
)

type DishService struct {
	repo *repository.DishRepo
}

func NewDishService(repo *repository.DishRepo) *DishService {
	return &DishService{repo: repo}
}

func (s *DishService) ListCategories() ([]model.DishCategory, error) {
	return s.repo.ListCategories()
}

func (s *DishService) ListDishes(categoryID uint) ([]model.Dish, error) {
	return s.repo.ListDishes(categoryID)
}

func (s *DishService) GetDish(id uint) (*model.Dish, error) {
	return s.repo.GetDishByID(id)
}

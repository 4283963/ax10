package repository

import (
	"ordering-system/model"

	"gorm.io/gorm"
)

type DishRepo struct {
	DB *gorm.DB
}

func NewDishRepo(db *gorm.DB) *DishRepo {
	return &DishRepo{DB: db}
}

func (r *DishRepo) ListCategories() ([]model.DishCategory, error) {
	var cats []model.DishCategory
	if err := r.DB.Order("sort ASC, id ASC").Find(&cats).Error; err != nil {
		return nil, err
	}
	return cats, nil
}

func (r *DishRepo) ListDishes(categoryID uint) ([]model.Dish, error) {
	var dishes []model.Dish
	q := r.DB.Where("status = ?", "on")
	if categoryID > 0 {
		q = q.Where("category_id = ?", categoryID)
	}
	if err := q.Order("id ASC").Find(&dishes).Error; err != nil {
		return nil, err
	}
	return dishes, nil
}

func (r *DishRepo) GetDishByID(id uint) (*model.Dish, error) {
	var d model.Dish
	if err := r.DB.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DishRepo) CreateCategory(c *model.DishCategory) error {
	return r.DB.Create(c).Error
}

func (r *DishRepo) CreateDish(d *model.Dish) error {
	return r.DB.Create(d).Error
}

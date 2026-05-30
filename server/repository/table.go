package repository

import (
	"ordering-system/model"

	"gorm.io/gorm"
)

type TableRepo struct {
	DB *gorm.DB
}

func NewTableRepo(db *gorm.DB) *TableRepo {
	return &TableRepo{DB: db}
}

func (r *TableRepo) GetByID(id string) (*model.Table, error) {
	var t model.Table
	if err := r.DB.Where("id = ?", id).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TableRepo) UpdateStatus(id, status string) error {
	return r.DB.Model(&model.Table{}).Where("id = ?", id).Update("status", status).Error
}

func (r *TableRepo) Create(t *model.Table) error {
	return r.DB.Create(t).Error
}

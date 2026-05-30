package service

import (
	"ordering-system/model"
	"ordering-system/repository"
)

type TableService struct {
	repo *repository.TableRepo
}

func NewTableService(repo *repository.TableRepo) *TableService {
	return &TableService{repo: repo}
}

func (s *TableService) GetTable(id string) (*model.Table, error) {
	return s.repo.GetByID(id)
}

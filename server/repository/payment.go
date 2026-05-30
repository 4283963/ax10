package repository

import (
	"ordering-system/model"

	"gorm.io/gorm"
)

type PaymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepo(db *gorm.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) Create(payment *model.Payment) error {
	return r.db.Create(payment).Error
}

func (r *PaymentRepo) CreateBatch(payments []*model.Payment) error {
	return r.db.CreateInBatches(payments, 100).Error
}

func (r *PaymentRepo) GetByID(id string) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.Where("id = ?", id).First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *PaymentRepo) GetByOrderID(orderID string) ([]*model.Payment, error) {
	var payments []*model.Payment
	err := r.db.Where("order_id = ?", orderID).Find(&payments).Error
	if err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *PaymentRepo) GetByOrderIDAndUser(orderID, userID string) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.Where("order_id = ? AND user_id = ?", orderID, userID).First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *PaymentRepo) UpdateStatus(id string, status model.PaymentStatus, payMethod string, transactionID string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if payMethod != "" {
		updates["pay_method"] = payMethod
	}
	if transactionID != "" {
		updates["transaction_id"] = transactionID
	}
	if status == model.PaymentStatusPaid {
		updates["pay_time"] = gorm.Expr("NOW()")
	}
	return r.db.Model(&model.Payment{}).Where("id = ?", id).Updates(updates).Error
}

func (r *PaymentRepo) CountPaidByOrderID(orderID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Payment{}).Where("order_id = ? AND status = ?", orderID, model.PaymentStatusPaid).Count(&count).Error
	return count, err
}

func (r *PaymentRepo) CountByOrderID(orderID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Payment{}).Where("order_id = ?", orderID).Count(&count).Error
	return count, err
}

func (r *PaymentRepo) GetPendingByOrderID(orderID string) ([]*model.Payment, error) {
	var payments []*model.Payment
	err := r.db.Where("order_id = ? AND status = ?", orderID, model.PaymentStatusPending).Find(&payments).Error
	if err != nil {
		return nil, err
	}
	return payments, nil
}

package prediction

import (
	"somat_be/model"
)

func (r *Repository) Create(pred *model.PredictionHistory) error {
	return r.db.Create(pred).Error
}

func (r *Repository) FindByUserID(userID uint) ([]model.PredictionHistory, error) {
	var histories []model.PredictionHistory
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&histories).Error
	return histories, err
}

func (r *Repository) FindByIDAndUserID(id uint, userID uint) (*model.PredictionHistory, error) {
	var pred model.PredictionHistory
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&pred).Error
	if err != nil {
		return nil, err
	}
	return &pred, nil
}

func (r *Repository) Delete(id uint, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.PredictionHistory{}).Error
}

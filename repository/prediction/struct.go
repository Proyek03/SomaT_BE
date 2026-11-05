package prediction

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewPredictionRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

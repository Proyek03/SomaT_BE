package routes

import (
	"gorm.io/gorm"
	"somat_be/controller/protected"
	"somat_be/controller/public"
	predictionRepo "somat_be/repository/prediction"
	userRepo "somat_be/repository/user"
)

var (
	AuthController       *public.AuthController
	PredictionController *protected.PredictionController
	HistoryController    *protected.HistoryController
	ProfileController    *protected.ProfileController
)

func Init(db *gorm.DB) {
	uRepo := userRepo.NewUserRepository(db)
	pRepo := predictionRepo.NewPredictionRepository(db)

	AuthController = public.NewAuthController(uRepo)
	PredictionController = protected.NewPredictionController(pRepo)
	HistoryController = protected.NewHistoryController(pRepo)
	ProfileController = protected.NewProfileController(uRepo, pRepo)
}

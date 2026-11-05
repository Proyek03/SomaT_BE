package protected

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"somat_be/model"
	"somat_be/pkg/exception"
	"somat_be/pkg/mlclient"
	"somat_be/repository"
)

type PredictionController struct {
	predRepo repository.PredictionRepository
}

func NewPredictionController(predRepo repository.PredictionRepository) *PredictionController {
	return &PredictionController{predRepo: predRepo}
}

func (c *PredictionController) Predict(ctx *fiber.Ctx) error {
	userIDVal := ctx.Locals("user_id")
	userID, ok := userIDVal.(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	file, err := ctx.FormFile("image")
	if err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Image file is required (form-data key: 'image')")
	}

	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to create upload directory")
	}

	ext := filepath.Ext(file.Filename)
	fileName := fmt.Sprintf("%d_%d%s", userID, time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, fileName)

	if err := ctx.SaveFile(file, filePath); err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to save uploaded image")
	}

	// Panggil ML Service
	mlResult, err := mlclient.PredictImage(filePath)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusBadGateway, "ML Service error: "+err.Error())
	}

	imageURL := "/uploads/" + fileName
	predHistory := model.PredictionHistory{
		UserID:         userID,
		ImagePath:      imageURL,
		Branch:         mlResult.Branch,
		OverallStatus:  mlResult.OverallStatus,
		FinalDiagnosis: mlResult.FinalDiagnosis,
		NumRegions:     mlResult.NumRegionsFound,
		AcceptedCount:  mlResult.AcceptedCount,
		ReviewCount:    mlResult.ReviewCount,
		InferenceTime:  mlResult.InferenceSeconds,
		FullResult:     mlResult.RawResult,
	}

	if err := c.predRepo.Create(&predHistory); err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to save prediction history")
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "Prediction processed successfully", fiber.Map{
		"history_id":      predHistory.ID,
		"image_url":       imageURL,
		"branch":          mlResult.Branch,
		"num_regions":     mlResult.NumRegionsFound,
		"accepted_count":  mlResult.AcceptedCount,
		"review_count":    mlResult.ReviewCount,
		"inference_time":  mlResult.InferenceSeconds,
		"overall_status":  mlResult.OverallStatus,
		"final_diagnosis": mlResult.FinalDiagnosis,
		"overview_image":  mlResult.OverviewImage,
		"regions":         mlResult.Regions,
	})
}

func (c *PredictionController) ExplainRegion(ctx *fiber.Ctx) error {
	userIDVal := ctx.Locals("user_id")
	userID, ok := userIDVal.(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	idStr := ctx.Params("id")
	if idStr == "" {
		idStr = ctx.Query("history_id")
	}

	idParam, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Invalid history ID parameter")
	}

	regionNumber := 1
	if regParam := ctx.Query("region"); regParam != "" {
		if parsed, err := strconv.Atoi(regParam); err == nil && parsed > 0 {
			regionNumber = parsed
		}
	} else if regIdxParam := ctx.Query("region_index"); regIdxParam != "" {
		if parsed, err := strconv.Atoi(regIdxParam); err == nil && parsed >= 0 {
			regionNumber = parsed + 1
		}
	}

	history, err := c.predRepo.FindByIDAndUserID(uint(idParam), userID)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusNotFound, "History record not found")
	}

	localPath := "." + history.ImagePath
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return exception.SendError(ctx, fiber.StatusNotFound, "Source image file not found on server")
	}

	explainResult, err := mlclient.ExplainRegion(localPath, regionNumber)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusBadGateway, "ML Explain Service error: "+err.Error())
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "Region explained successfully", explainResult)
}

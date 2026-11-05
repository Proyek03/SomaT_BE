package protected

import (
	"encoding/json"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"somat_be/pkg/exception"
	"somat_be/repository"
)

type HistoryController struct {
	predRepo repository.PredictionRepository
}

func NewHistoryController(predRepo repository.PredictionRepository) *HistoryController {
	return &HistoryController{predRepo: predRepo}
}

func (c *HistoryController) GetHistory(ctx *fiber.Ctx) error {
	userIDVal := ctx.Locals("user_id")
	userID, ok := userIDVal.(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	histories, err := c.predRepo.FindByUserID(userID)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to retrieve history")
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "History retrieved successfully", histories)
}

func (c *HistoryController) GetHistoryDetail(ctx *fiber.Ctx) error {
	userIDVal := ctx.Locals("user_id")
	userID, ok := userIDVal.(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	idParam, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Invalid history ID parameter")
	}

	history, err := c.predRepo.FindByIDAndUserID(uint(idParam), userID)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusNotFound, "History record not found")
	}

	var parsedResult interface{}
	_ = json.Unmarshal([]byte(history.FullResult), &parsedResult)

	return exception.SendSuccess(ctx, fiber.StatusOK, "History detail retrieved successfully", fiber.Map{
		"id":              history.ID,
		"image_path":      history.ImagePath,
		"branch":          history.Branch,
		"overall_status":  history.OverallStatus,
		"final_diagnosis": history.FinalDiagnosis,
		"num_regions":     history.NumRegions,
		"accepted_count":  history.AcceptedCount,
		"review_count":    history.ReviewCount,
		"inference_time":  history.InferenceTime,
		"created_at":      history.CreatedAt,
		"detail":          parsedResult,
	})
}

func (c *HistoryController) DeleteHistory(ctx *fiber.Ctx) error {
	userIDVal := ctx.Locals("user_id")
	userID, ok := userIDVal.(uint)
	if !ok {
		return exception.SendError(ctx, fiber.StatusUnauthorized, "Unauthorized user context")
	}

	idParam, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return exception.SendError(ctx, fiber.StatusBadRequest, "Invalid history ID parameter")
	}

	if err := c.predRepo.Delete(uint(idParam), userID); err != nil {
		return exception.SendError(ctx, fiber.StatusInternalServerError, "Failed to delete history record")
	}

	return exception.SendSuccess(ctx, fiber.StatusOK, "History record deleted successfully", nil)
}

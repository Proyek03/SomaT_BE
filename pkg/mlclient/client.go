package mlclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"somat_be/config"
)

type MLPredictionResponse struct {
	Branch           string      `json:"branch"`
	NumRegionsFound  int         `json:"num_regions_found"`
	AcceptedCount    int         `json:"accepted_count"`
	ReviewCount      int         `json:"review_count"`
	InferenceSeconds float64     `json:"inference_seconds"`
	OverallStatus    string      `json:"overall_status"`
	FinalDiagnosis   *string     `json:"final_diagnosis"`
	OverviewImage    string      `json:"overview_image,omitempty"`
	Regions          interface{} `json:"regions"`
	RawResult        string      `json:"-"`
}

type MLExplainResponse struct {
	RegionNumber   int     `json:"region_number"`
	TargetClass    string  `json:"target_class"`
	PipelineStatus string  `json:"pipeline_status"`
	FinalDiagnosis *string `json:"final_diagnosis"`
	CropImage      string  `json:"crop_image"`
	IACEImage      string  `json:"iace_image"`
	GradcamOverlay string  `json:"gradcam_overlay"`
}

func getURLs() (string, string) {
	raw := config.MLServiceURL
	baseURL := strings.TrimSuffix(strings.TrimRight(raw, "/"), "/predict")
	return baseURL + "/predict", baseURL + "/explain-region"
}

func PredictImage(filePath string) (*MLPredictionResponse, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filepath.Base(filePath)))
	ext := strings.ToLower(filepath.Ext(filePath))
	cType := "image/jpeg"
	if ext == ".png" {
		cType = "image/png"
	} else if ext == ".webp" {
		cType = "image/webp"
	}
	h.Set("Content-Type", cType)

	part, err := writer.CreatePart(h)
	if err != nil {
		return nil, fmt.Errorf("failed to create form part: %w", err)
	}

	if _, err = io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("failed to copy file bytes: %w", err)
	}
	writer.Close()

	predictURL, _ := getURLs()
	client := &http.Client{Timeout: 180 * time.Second}
	req, err := http.NewRequest("POST", predictURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create http request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request to ML service: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read ML response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ML service error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var result MLPredictionResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to parse ML service response: %w", err)
	}
	result.RawResult = string(respBytes)

	return &result, nil
}

func ExplainRegion(filePath string, regionNumber int) (*MLExplainResponse, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	if err := writer.WriteField("region_number", strconv.Itoa(regionNumber)); err != nil {
		return nil, fmt.Errorf("failed to write region_number field: %w", err)
	}

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filepath.Base(filePath)))
	ext := strings.ToLower(filepath.Ext(filePath))
	cType := "image/jpeg"
	if ext == ".png" {
		cType = "image/png"
	}
	h.Set("Content-Type", cType)

	part, err := writer.CreatePart(h)
	if err != nil {
		return nil, fmt.Errorf("failed to create form part: %w", err)
	}

	if _, err = io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("failed to copy file bytes: %w", err)
	}
	writer.Close()

	_, explainURL := getURLs()
	client := &http.Client{Timeout: 60 * time.Second}
	req, err := http.NewRequest("POST", explainURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create http request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request to ML explain-region: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read ML response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ML service explain error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var result MLExplainResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to parse ML explain response: %w", err)
	}

	return &result, nil
}

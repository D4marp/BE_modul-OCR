package handlers

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"ocr-backend/config"
	"ocr-backend/database"
	"ocr-backend/models"
	"ocr-backend/services"

	"github.com/gin-gonic/gin"
)

var allowedMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func Scan(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "File tidak ditemukan"})
		return
	}
	defer file.Close()

	maxBytes := int64(config.C.MaxFileSizeMB) * 1024 * 1024
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Gagal membaca file"})
		return
	}
	if int64(len(data)) > maxBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"detail": fmt.Sprintf("File melebihi %dMB.", config.C.MaxFileSizeMB),
		})
		return
	}

	// Detect MIME from actual bytes — more reliable than client-supplied header
	ct := http.DetectContentType(data)
	if !allowedMIME[ct] {
		c.JSON(http.StatusBadRequest, gin.H{
			"detail": fmt.Sprintf("Format tidak didukung (%s). Gunakan JPG/PNG/WEBP.", ct),
		})
		return
	}

	result, err := services.ProcessImage(data, config.C.OCRLanguages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Gagal proses OCR: " + err.Error()})
		return
	}

	record := models.ScanResult{
		Filename:   header.Filename,
		Text:       result.Text,
		Confidence: result.Confidence,
		Language:   config.C.OCRLanguages,
		FileSize:   len(data),
	}
	database.DB.Create(&record)

	c.JSON(http.StatusOK, gin.H{
		"success":            true,
		"text":               result.Text,
		"confidence":         result.Confidence,
		"processing_time_ms": result.ProcessingTimeMs,
		"scan_id":            record.ID,
	})
}

func History(c *gin.Context) {
	skip, _  := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	var records []models.ScanResult
	database.DB.Order("created_at desc").Offset(skip).Limit(limit).Find(&records)
	c.JSON(http.StatusOK, records)
}

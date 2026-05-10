package services

import (
	"time"

	"github.com/otiai10/gosseract/v2"
)

type OCRResult struct {
	Text             string
	Confidence       float64
	ProcessingTimeMs int
}

// ProcessImage runs Tesseract OCR on raw image bytes.
// langs format: "ind+eng" (Tesseract language codes joined by +)
func ProcessImage(imageBytes []byte, langs string) (*OCRResult, error) {
	start := time.Now()

	client := gosseract.NewClient()
	defer client.Close()

	if err := client.SetLanguage(langs); err != nil {
		// fall back to English if requested langs not installed
		_ = client.SetLanguage("eng")
	}

	if err := client.SetImageFromBytes(imageBytes); err != nil {
		return nil, err
	}

	text, err := client.Text()
	if err != nil {
		return nil, err
	}

	// Gather per-word confidence and normalise to 0–1
	boxes, _ := client.GetBoundingBoxesVerbose()
	var total float64
	for _, b := range boxes {
		total += float64(b.Confidence)
	}
	avgConf := 0.0
	if len(boxes) > 0 {
		avgConf = (total / float64(len(boxes))) / 100.0
	}

	return &OCRResult{
		Text:             text,
		Confidence:       avgConf,
		ProcessingTimeMs: int(time.Since(start).Milliseconds()),
	}, nil
}

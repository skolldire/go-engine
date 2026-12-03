package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/skolldire/go-engine/aws/rekognition"
	"github.com/skolldire/go-engine/presets/httpapi"
)

const imageMaxBytes = rekognition.MaxImageBytes

type labelDetector interface {
	DetectLabels(context.Context, string) ([]rekognition.Label, error)
}

type imageUpload struct {
	archive  uploadArchive
	detector labelDetector
}

type imageResult struct {
	ObjectKey string              `json:"object_key"`
	Labels    []rekognition.Label `json:"labels"`
}

func (s imageUpload) route() httpapi.Route {
	return httpapi.Route{Method: http.MethodPost, Pattern: "/images/labels", Handler: http.HandlerFunc(s.upload)}
}

func (s imageUpload) upload(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, imageMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "image exceeds size limit", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "could not read image", http.StatusBadRequest)
		return
	}
	var extension string
	switch http.DetectContentType(body) {
	case "image/png":
		extension = ".png"
	case "image/jpeg":
		extension = ".jpg"
	default:
		http.Error(w, "upload a PNG or JPEG image", http.StatusUnsupportedMediaType)
		return
	}
	key := "images/" + rand.Text() + extension
	if err := s.archive.Put(r.Context(), key, bytes.NewReader(body)); err != nil {
		http.Error(w, "image storage unavailable", http.StatusBadGateway)
		return
	}
	labels, err := s.detector.DetectLabels(r.Context(), key)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, rekognition.ErrInvalidImage) {
			status = http.StatusUnprocessableEntity
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(struct {
			ObjectKey string `json:"object_key"`
			Error     string `json:"error"`
		}{key, "image labeling failed"})
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(imageResult{ObjectKey: key, Labels: labels})
}

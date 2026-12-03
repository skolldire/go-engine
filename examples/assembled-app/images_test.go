package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/storage"
)

func checkImageUpload(t *testing.T, ctx context.Context, archive *storage.Client, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const path = "/images/labels"
	if status, _, _ := request(http.MethodPost, path, "unsupported content"); status != http.StatusUnsupportedMediaType {
		t.Fatalf("unsupported image: HTTP %d", status)
	}
	// A single color gives the emulator's composition detector a known label.
	frame := image.NewRGBA(image.Rect(0, 0, 128, 128))
	draw.Draw(frame, frame.Bounds(), image.NewUniform(color.RGBA{R: 220, A: 255}), image.Point{}, draw.Src)
	var input bytes.Buffer
	if err := png.Encode(&input, frame); err != nil {
		t.Fatal(err)
	}
	status, _, body := request(http.MethodPost, path, input.String())
	var result imageResult
	if err := json.Unmarshal([]byte(body), &result); err != nil || status != http.StatusCreated ||
		!strings.HasPrefix(result.ObjectKey, "images/") || !strings.HasSuffix(result.ObjectKey, ".png") {
		t.Fatalf("label image: HTTP %d, body %s, error %v", status, body, err)
	}
	found := false
	for _, label := range result.Labels {
		if label.Name == "" || label.Confidence < 55 || label.Confidence > 100 {
			t.Fatalf("invalid label: %+v", label)
		}
		found = found || (label.Name == "Monochrome" && label.Confidence == 100)
	}
	if !found {
		t.Fatalf("expected Monochrome at 100%%, got %+v", result.Labels)
	}
	stored, err := archive.Get(ctx, result.ObjectKey)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, input.Bytes()) {
		t.Fatal("S3 image differs from uploaded bytes")
	}
}

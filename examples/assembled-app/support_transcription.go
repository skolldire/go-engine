package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/transcribe"
	"github.com/skolldire/go-engine/config"
	transcribeprovider "github.com/skolldire/go-engine/engine/providers/aws/transcribe"
	"github.com/skolldire/go-engine/presets/httpapi"
)

const maxVoiceBytes = 8 << 20
const voiceJobPrefix = "support-voice-"

type supportTranscription struct {
	client      *transcribe.Client
	audio       *storage.Client
	transcripts *storage.Client
}

type supportTranscriptionResult struct {
	Job        transcribe.Job         `json:"job"`
	Transcript *transcribe.Transcript `json:"transcript,omitempty"`
}

func openSupportTranscriptionRoutes(ctx context.Context, settings *config.Snapshot, session *core.Session, profile string) ([]httpapi.Route, error) {
	if profile == "" {
		return nil, nil
	}
	client, err := transcribeprovider.Open(ctx, settings, session, transcribeprovider.Config{Instance: profile}, transcribe.Dependencies{})
	if err != nil {
		return nil, err
	}
	audio, err := storage.New(session, storage.Config{Bucket: client.InputBucket(), MaxObjectBytes: maxVoiceBytes}, storage.Dependencies{})
	if err != nil {
		return nil, err
	}
	transcripts, err := storage.New(session, storage.Config{Bucket: client.OutputBucket(), MaxObjectBytes: transcribe.MaxTranscriptBytes}, storage.Dependencies{})
	if err != nil {
		return nil, err
	}
	service := supportTranscription{client: client, audio: audio, transcripts: transcripts}
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: "/support/transcriptions", Handler: http.HandlerFunc(service.upload)},
		{Method: http.MethodGet, Pattern: "/support/transcriptions/{id}", Handler: http.HandlerFunc(service.status)},
	}, nil
}

func voiceKey(id transcribe.JobID) string { return "voice/" + string(id) + ".wav" }

func (s supportTranscription) upload(w http.ResponseWriter, r *http.Request) {
	wav, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxVoiceBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "audio exceeds size limit", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "could not read audio", http.StatusBadRequest)
		return
	}
	if len(wav) < 44 || string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" ||
		uint64(binary.LittleEndian.Uint32(wav[4:8]))+8 != uint64(len(wav)) {
		http.Error(w, "upload a WAV file", http.StatusUnsupportedMediaType)
		return
	}
	id := transcribe.JobID(voiceJobPrefix + rand.Text())
	key := voiceKey(id)
	if err := s.audio.Put(r.Context(), key, bytes.NewReader(wav)); err != nil {
		http.Error(w, "audio storage unavailable", http.StatusBadGateway)
		return
	}
	job, err := s.client.Start(r.Context(), transcribe.StartRequest{ID: id, InputKey: key, Format: transcribe.WAV})
	if err != nil {
		http.Error(w, "transcription could not be started", http.StatusBadGateway)
		return
	}
	w.Header().Set("Location", "/support/transcriptions/"+string(id))
	writeTranscription(w, http.StatusAccepted, supportTranscriptionResult{Job: job})
}

func (s supportTranscription) status(w http.ResponseWriter, r *http.Request) {
	id := transcribe.JobID(r.PathValue("id"))
	if !strings.HasPrefix(string(id), voiceJobPrefix) || id.Validate() != nil {
		http.NotFound(w, r)
		return
	}
	job, err := s.client.Status(r.Context(), id)
	if errors.Is(err, core.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "transcription status unavailable", http.StatusBadGateway)
		return
	}
	result := supportTranscriptionResult{Job: job}
	if job.State == transcribe.Completed {
		object, err := s.transcripts.Get(r.Context(), job.OutputKey)
		if err != nil {
			http.Error(w, "transcript storage unavailable", http.StatusBadGateway)
			return
		}
		transcript, err := transcribe.DecodeTranscript(object)
		if err != nil || transcript.ID != id {
			http.Error(w, "invalid transcript document", http.StatusBadGateway)
			return
		}
		result.Transcript = &transcript
	}
	writeTranscription(w, http.StatusOK, result)
}

func writeTranscription(w http.ResponseWriter, status int, result supportTranscriptionResult) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(result)
}

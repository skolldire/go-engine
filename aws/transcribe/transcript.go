package transcribe

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// MaxTranscriptBytes bounds the size of a JSON transcript accepted by the decoder.
const MaxTranscriptBytes = 8 << 20

// Transcript is the typed text from a completed Amazon Transcribe document.
type Transcript struct {
	ID   JobID  `json:"id"`
	Text string `json:"text"`
}

// DecodeTranscript decodes the JSON object stored by Transcribe. A present
// empty transcript is valid when the service detected no speech.
func DecodeTranscript(data []byte) (Transcript, error) {
	if len(data) > MaxTranscriptBytes {
		return Transcript{}, errors.New("transcript document exceeds 8 MiB")
	}
	var file struct {
		ID      JobID `json:"jobName"`
		State   State `json:"status"`
		Results struct {
			Transcripts []struct {
				Text *string `json:"transcript"`
			} `json:"transcripts"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return Transcript{}, fmt.Errorf("decode transcription document: %w", err)
	}
	if file.ID.Validate() != nil || file.State != Completed || len(file.Results.Transcripts) == 0 {
		return Transcript{}, errors.New("document is missing a completed transcript and job ID")
	}
	phrases := make([]string, 0, len(file.Results.Transcripts))
	for _, part := range file.Results.Transcripts {
		if part.Text == nil {
			return Transcript{}, errors.New("transcript entry is missing text")
		}
		phrases = append(phrases, *part.Text)
	}
	return Transcript{ID: file.ID, Text: strings.Join(phrases, "\n")}, nil
}

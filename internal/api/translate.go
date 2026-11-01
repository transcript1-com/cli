package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
)

type translateBody struct {
	Language string `json:"language"`
}

// Translate asks for a translation of a completed transcription; repeating it is safe and retries a failed one.
func (c *Client) Translate(ctx context.Context, id, language string) (*Translation, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, err
	}

	res, err := c.postJSON(ctx, "/v1/transcriptions/"+url.PathEscape(id)+"/translations", nil, hex.EncodeToString(raw[:]), translateBody{Language: language})
	if err != nil {
		return nil, err
	}

	var out struct {
		Language string `json:"language"`
		Status   string `json:"status"`
	}
	if err := decodeJSON(res, &out); err != nil {
		return nil, err
	}

	return &Translation{Language: out.Language, Status: out.Status}, nil
}

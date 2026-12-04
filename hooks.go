package accounting

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

const MaxHookPayloadBytes = 1 << 20

var (
	ErrHookMethodNotAllowed     = errors.New("hook request method must be POST")
	ErrHookUnsupportedMediaType = errors.New("hook request content type must be application/json")
	ErrHookPayloadTooLarge      = errors.New("hook payload exceeds 1 MiB")
	ErrInvalidHookPayload       = errors.New("invalid hook payload")
)

func DecodeHookRequest(r *http.Request) (HookPayload, error) {
	if r.Method != http.MethodPost {
		return HookPayload{}, ErrHookMethodNotAllowed
	}
	if contentType := r.Header.Get("Content-Type"); contentType != "" {
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil || !strings.EqualFold(mediaType, "application/json") {
			return HookPayload{}, ErrHookUnsupportedMediaType
		}
	}
	return DecodeHookPayload(r.Body)
}

func DecodeHookPayload(r io.Reader) (HookPayload, error) {
	limited := &io.LimitedReader{R: r, N: MaxHookPayloadBytes + 1}
	body, err := io.ReadAll(limited)
	if err != nil {
		return HookPayload{}, fmt.Errorf("%w: %v", ErrInvalidHookPayload, err)
	}
	if len(body) > MaxHookPayloadBytes {
		return HookPayload{}, ErrHookPayloadTooLarge
	}

	var payload HookPayload
	if len(bytes.TrimSpace(body)) == 0 {
		return HookPayload{}, ErrInvalidHookPayload
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&payload); err != nil {
		return HookPayload{}, fmt.Errorf("%w: %v", ErrInvalidHookPayload, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return HookPayload{}, ErrInvalidHookPayload
	}
	if strings.TrimSpace(payload.PluginID) == "" || strings.TrimSpace(payload.PluginName) == "" ||
		strings.TrimSpace(payload.Handler) == "" || strings.TrimSpace(payload.Event.Type) == "" ||
		strings.TrimSpace(payload.Event.TenantID) == "" {
		return HookPayload{}, ErrInvalidHookPayload
	}
	return payload, nil
}

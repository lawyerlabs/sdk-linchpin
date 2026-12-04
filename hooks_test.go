package accounting

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

const validHookPayload = `{
	"plugin_id":"9be3902d-b850-4a04-8a05-75417f670c3c",
	"plugin_name":"example",
	"handler":"invoiceCreated",
	"event":{
		"type":"invoice.created",
		"tenant_id":"01317ea4-e4a3-4986-b36a-4a9ff64d72d0",
		"data":{"invoice_id":"inv_123"},
		"time":"2026-10-18T12:00:00Z"
	}
}`

func TestDecodeHookRequestValidHostPayload(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "/hooks/invoice", strings.NewReader(validHookPayload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	payload, err := DecodeHookRequest(req)
	if err != nil {
		t.Fatalf("DecodeHookRequest() error = %v", err)
	}
	if payload.PluginID != "9be3902d-b850-4a04-8a05-75417f670c3c" || payload.PluginName != "example" || payload.Handler != "invoiceCreated" {
		t.Fatalf("unexpected plugin payload: %+v", payload)
	}
	if payload.Event.Type != "invoice.created" || payload.Event.TenantID != "01317ea4-e4a3-4986-b36a-4a9ff64d72d0" {
		t.Fatalf("unexpected event: %+v", payload.Event)
	}
}

func TestDecodeHookRequestDoesNotRequireHostHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "/hooks/invoice", strings.NewReader(validHookPayload))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := DecodeHookRequest(req); err != nil {
		t.Fatalf("DecodeHookRequest() error = %v", err)
	}
}

func TestDecodeHookRequestRejectsMethodAndMediaType(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		contentType string
		want        error
	}{
		{name: "wrong method", method: http.MethodGet, contentType: "application/json", want: ErrHookMethodNotAllowed},
		{name: "wrong media type", method: http.MethodPost, contentType: "text/plain", want: ErrHookUnsupportedMediaType},
		{name: "malformed media type", method: http.MethodPost, contentType: "application/json; charset", want: ErrHookUnsupportedMediaType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, "/hooks/invoice", strings.NewReader(validHookPayload))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", tt.contentType)
			if _, err := DecodeHookRequest(req); !errors.Is(err, tt.want) {
				t.Fatalf("DecodeHookRequest() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestDecodeHookPayloadRejectsInvalidJSON(t *testing.T) {
	for _, body := range []string{"", `{`, validHookPayload + `{}`, validHookPayload + ` null`} {
		if _, err := DecodeHookPayload(strings.NewReader(body)); !errors.Is(err, ErrInvalidHookPayload) {
			t.Errorf("DecodeHookPayload(%q) error = %v, want %v", body, err, ErrInvalidHookPayload)
		}
	}
}

func TestDecodeHookPayloadRejectsOversizedBody(t *testing.T) {
	body := strings.Repeat(" ", MaxHookPayloadBytes+1)
	if _, err := DecodeHookPayload(strings.NewReader(body)); !errors.Is(err, ErrHookPayloadTooLarge) {
		t.Fatalf("DecodeHookPayload() error = %v, want %v", err, ErrHookPayloadTooLarge)
	}
}

func TestDecodeHookPayloadRejectsMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "plugin id", body: `{"plugin_name":"example","handler":"h","event":{"type":"x","tenant_id":"t"}}`},
		{name: "plugin name", body: `{"plugin_id":"p","handler":"h","event":{"type":"x","tenant_id":"t"}}`},
		{name: "handler", body: `{"plugin_id":"p","plugin_name":"example","event":{"type":"x","tenant_id":"t"}}`},
		{name: "event type", body: `{"plugin_id":"p","plugin_name":"example","handler":"h","event":{"tenant_id":"t"}}`},
		{name: "event tenant id", body: `{"plugin_id":"p","plugin_name":"example","handler":"h","event":{"type":"x"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DecodeHookPayload(strings.NewReader(tt.body)); !errors.Is(err, ErrInvalidHookPayload) {
				t.Fatalf("DecodeHookPayload() error = %v, want %v", err, ErrInvalidHookPayload)
			}
		})
	}
}

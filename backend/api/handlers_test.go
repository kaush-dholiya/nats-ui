package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nats-ui/config"
	"nats-ui/internal/natstest"
	"nats-ui/models"
	natsBridge "nats-ui/nats"

	"github.com/gofiber/fiber/v2"
)

func TestBulkDeleteEndpoints(t *testing.T) {
	url, js := natstest.Start(t)
	natstest.AddStream(t, js, "A")
	natstest.AddStream(t, js, "B", "w1", "w2")

	bridge := natsBridge.NewBridge(config.LoadTimeoutConfig())
	if _, err := bridge.Connect(models.Connection{ID: "c1", URL: url}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { bridge.Disconnect("c1") })
	app := fiber.New()
	NewHandler(nil, bridge).RegisterRoutes(app) // these routes never use the store

	tests := []struct {
		name, path, body string
		status           int
		want             string // exact response, or "" to only check the status
	}{
		{"streams: partial success", "/c1/streams/bulk-delete", `{"streams":["A","MISSING"]}`, 200,
			`{"deleted":1,"failed":[{"name":"MISSING","error":"nats: stream not found"}]}`},
		{"streams: empty list", "/c1/streams/bulk-delete", `{"streams":[]}`, 400, `{"error":"streams is required"}`},
		{"streams: malformed body", "/c1/streams/bulk-delete", `{`, 400, ""},
		{"streams: not connected", "/other/streams/bulk-delete", `{"streams":["B"]}`, 500, `{"error":"not connected"}`},
		{"consumers: success", "/c1/consumers/bulk-delete", `{"consumers":[{"streamName":"B","name":"w1"}]}`, 200,
			`{"deleted":1,"failed":[]}`},
		{"consumers: empty list", "/c1/consumers/bulk-delete", `{}`, 400, `{"error":"consumers is required"}`},
		{"consumers: malformed body", "/c1/consumers/bulk-delete", `{`, 400, ""},
		{"consumers: not connected", "/other/consumers/bulk-delete", `{"consumers":[{"streamName":"B","name":"w2"}]}`, 500,
			`{"error":"not connected"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/connections"+tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req, 10_000)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tt.status {
				t.Errorf("status %d, want %d (%s)", res.StatusCode, tt.status, body)
			}
			if tt.want != "" && string(body) != tt.want {
				t.Errorf("body %s, want %s", body, tt.want)
			}
		})
	}
}

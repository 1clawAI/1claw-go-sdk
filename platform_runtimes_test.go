package oneclaw

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	testConnID    = "conn-1"
	testRuntimeID = "rt-1"
	testRTPath    = "/v1/platform/connections/conn-1/runtimes/rt-1"
)

func runtimeJSON(status string) map[string]interface{} {
	return map[string]interface{}{
		"id": testRuntimeID, "agent_id": "a1", "name": "bot", "status": status,
		"expose_http": false, "shell_access_enabled": false,
		"keep_warm": true, "persistent_volume": true,
		"created_at": "2026-11-29T00:00:00Z", "updated_at": "2026-11-29T00:00:00Z",
	}
}

func newPlatformTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	client, err := New(WithBaseURL(server.URL), WithToken("eyJ.test"))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestPlatform_ConnectionRuntimeLifecycle(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		status int
		call   func(c *Client) (*Runtime, error)
	}{
		{"start", testRTPath + "/start", http.StatusAccepted, func(c *Client) (*Runtime, error) {
			return c.Platform.StartConnectionRuntime(context.Background(), testConnID, testRuntimeID)
		}},
		{"stop", testRTPath + "/stop", http.StatusOK, func(c *Client) (*Runtime, error) {
			return c.Platform.StopConnectionRuntime(context.Background(), testConnID, testRuntimeID)
		}},
		{"restart", testRTPath + "/restart", http.StatusOK, func(c *Client) (*Runtime, error) {
			return c.Platform.RestartConnectionRuntime(context.Background(), testConnID, testRuntimeID)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newPlatformTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path || r.Method != http.MethodPost {
					t.Errorf("path=%s method=%s", r.URL.Path, r.Method)
				}
				if r.Header.Get("Authorization") != "Bearer eyJ.test" {
					t.Error("missing or invalid Authorization header")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				json.NewEncoder(w).Encode(runtimeJSON("running"))
			})
			rt, err := tc.call(client)
			if err != nil {
				t.Fatalf("%s error = %v", tc.name, err)
			}
			if rt == nil || rt.ID != testRuntimeID || !rt.KeepWarm || !rt.PersistentVolume {
				t.Errorf("rt = %+v", rt)
			}
		})
	}
}

func TestPlatform_UpdateConnectionRuntime(t *testing.T) {
	client := newPlatformTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != testRTPath || r.Method != http.MethodPatch {
			t.Errorf("path=%s method=%s", r.URL.Path, r.Method)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["keep_warm"] != true || body["persistent_volume"] != false || body["name"] != "renamed" {
			t.Errorf("body = %v", body)
		}
		if _, ok := body["slug"]; ok {
			t.Errorf("unset field sent: %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(runtimeJSON("running"))
	})
	yes, no, name := true, false, "renamed"
	rt, err := client.Platform.UpdateConnectionRuntime(context.Background(), testConnID, testRuntimeID, UpdateConnectionRuntimeRequest{
		Name: &name, KeepWarm: &yes, PersistentVolume: &no,
	})
	if err != nil {
		t.Fatalf("Update error = %v", err)
	}
	if rt == nil || rt.ID != testRuntimeID {
		t.Errorf("rt = %+v", rt)
	}
}

func TestPlatform_GetConnectionRuntimeLogs(t *testing.T) {
	for _, tc := range []struct {
		tail      int
		wantQuery string
	}{{50, "tail=50"}, {0, ""}} {
		client := newPlatformTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != testRTPath+"/logs" || r.Method != http.MethodGet {
				t.Errorf("path=%s method=%s", r.URL.Path, r.Method)
			}
			if r.URL.RawQuery != tc.wantQuery {
				t.Errorf("query = %q, want %q", r.URL.RawQuery, tc.wantQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"entries": []map[string]interface{}{
					{"timestamp": "2026-11-29T00:00:00Z", "message": "hello"},
					{"message": "no timestamp"},
				},
			})
		})
		resp, err := client.Platform.GetConnectionRuntimeLogs(context.Background(), testConnID, testRuntimeID, tc.tail)
		if err != nil {
			t.Fatalf("Logs error = %v", err)
		}
		if resp == nil || len(resp.Entries) != 2 || resp.Entries[0].Message != "hello" {
			t.Errorf("resp = %+v", resp)
		}
	}
}

func TestPlatform_CreateConnectionRuntime_KeepWarm(t *testing.T) {
	client := newPlatformTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/platform/connections/conn-1/runtimes" || r.Method != http.MethodPost {
			t.Errorf("path=%s method=%s", r.URL.Path, r.Method)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["keep_warm"] != true || body["persistent_volume"] != true || body["name"] != "bot" {
			t.Errorf("body = %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(runtimeJSON("starting"))
	})
	yes := true
	rt, err := client.Platform.CreateConnectionRuntime(context.Background(), testConnID, CreateConnectionRuntimeRequest{
		Name: "bot", Preset: "medium", KeepWarm: &yes, PersistentVolume: &yes,
	})
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}
	if rt == nil || rt.Status != "starting" {
		t.Errorf("rt = %+v", rt)
	}
}

func TestRuntimes_CreateSendsKeepWarmAndVolume(t *testing.T) {
	client := newPlatformTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/runtimes" || r.Method != http.MethodPost {
			t.Errorf("path=%s method=%s", r.URL.Path, r.Method)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["keep_warm"] != true || body["persistent_volume"] != true {
			t.Errorf("body = %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(runtimeJSON("starting"))
	})
	yes := true
	rt, err := client.Runtimes.Create(context.Background(), CreateRuntimeParams{
		AgentID: "a1", Name: "bot", Preset: "medium", KeepWarm: &yes, PersistentVolume: &yes,
	})
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}
	if !rt.KeepWarm || !rt.PersistentVolume {
		t.Errorf("rt = %+v", rt)
	}
}

package oneclaw

import (
	"context"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc, opts ...Option) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := New(append([]Option{WithBaseURL(server.URL), WithToken("eyJ.test")}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestErrorsMatchTheirSentinel(t *testing.T) {
	for status, sentinel := range map[int]error{
		400: ErrValidation,
		401: ErrUnauthorized,
		402: ErrPaymentRequired,
		404: ErrNotFound,
		429: ErrRateLimited,
		500: ErrServerError,
	} {
		client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(status)
			w.Write([]byte(`{"type":"t","title":"Nope","status":1,"detail":"no such thing"}`))
		})
		// One call goes through the generated client, the other through doJSON.
		_, generated := client.Secrets.Get(context.Background(), "v1", "a")
		_, manual := client.Cards.List(context.Background())
		for name, err := range map[string]error{"Secrets.Get": generated, "Cards.List": manual} {
			if !errors.Is(err, sentinel) {
				t.Errorf("%d %s: errors.Is(%v, %v) = false", status, name, err, sentinel)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != status {
				t.Errorf("%d %s: not an *APIError with that status: %#v", status, name, err)
			} else if apiErr.Message != "Nope" || apiErr.Detail != "no such thing" {
				t.Errorf("%d %s: message = %q, detail = %q", status, name, apiErr.Message, apiErr.Detail)
			}
		}
	}
}

// The generated client puts the decode error where the status line was when a body does not match the spec.
func TestErrorStatusSurvivesAnUnexpectedBody(t *testing.T) {
	for contentType, body := range map[string]string{
		"text/html":        "<h1>not here</h1>",
		"application/json": `{"error":"x"}`,
	} {
		for status, sentinel := range map[int]error{402: ErrPaymentRequired, 404: ErrNotFound} {
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", contentType)
				w.WriteHeader(status)
				// A test server: the client reads this, no browser does.
				w.Write([]byte(body)) // nosemgrep
			})
			_, get := client.Secrets.Get(context.Background(), "v1", "a")
			del := client.Secrets.Delete(context.Background(), "v1", "a")
			for name, err := range map[string]error{"Get": get, "Delete": del} {
				if !errors.Is(err, sentinel) {
					t.Errorf("%d %s %s: errors.Is(%v, %v) = false", status, contentType, name, err, sentinel)
				}
			}
		}
	}
}

func TestErrorKeepsABodyThatIsNotProblemJSON(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"reason_code":"over_limit"}`))
	})
	_, err := client.Cards.List(context.Background())
	if err == nil || !strings.Contains(err.Error(), "over_limit") || !strings.Contains(err.Error(), "403") {
		t.Errorf("err = %v", err)
	}
}

func TestQueryValuesAreEscaped(t *testing.T) {
	var got url.Values
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		w.Write([]byte(`{}`))
	})
	ctx, odd := context.Background(), "a&b=c d#e"

	client.PendingApprovals.List(ctx, ListPendingApprovalsParams{Status: odd, AgentID: odd, Limit: 5, Offset: 10})
	if got.Get("status") != odd || got.Get("agent_id") != odd || got.Get("limit") != "5" || got.Get("offset") != "10" {
		t.Errorf("pending approvals query = %v", got)
	}
	client.ContractAbis.List(ctx, odd)
	if got.Get("chain") != odd {
		t.Errorf("contract abis query = %v", got)
	}
	client.Treasury.ListProposals(ctx, "t1", &odd)
	if got.Get("status") != odd {
		t.Errorf("proposals query = %v", got)
	}
}

func TestRetryPauseStopsWhenTheContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusInternalServerError)
		time.AfterFunc(20*time.Millisecond, cancel)
	})
	start := time.Now()
	_, err := client.Cards.List(ctx)
	if !errors.Is(err, context.Canceled) || attempts != 1 || time.Since(start) > 90*time.Millisecond {
		t.Errorf("err = %v after %d attempts and %v", err, attempts, time.Since(start))
	}
}

func TestWithHTTPClientKeepsRedirectPolicyAndCookieJar(t *testing.T) {
	jar, _ := cookiejar.New(nil)
	stop := errors.New("no redirects")
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	}, WithHTTPClient(&http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return stop }}))

	if _, err := client.Cards.List(context.Background()); !errors.Is(err, stop) {
		t.Errorf("err = %v, want the redirect policy's", err)
	}
	if client.api.GetConfig().HTTPClient.Jar != jar {
		t.Error("cookie jar was dropped")
	}
}

package hunter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestClient_FindEmail(t *testing.T) {
	results, err := client.FindEmail(Params{
		"domain":     "asana.com",
		"first_name": "Dustin",
		"last_name":  "Moskovitz",
	})
	if err != nil {
		t.Fatal(err)
	}
	if results.Data.Email != "dustin@asana.com" {
		t.Error("unable to find known email", results)
	}
}

func TestClient_FindEmailWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	results, err := client.FindEmailWithContext(ctx, Params{
		"domain":     "asana.com",
		"first_name": "Dustin",
		"last_name":  "Moskovitz",
	})
	if err != nil {
		t.Fatal(err)
	}
	if results.Data.Email != "dustin@asana.com" {
		t.Error("unable to find known email", results)
	}
}

// redirectTransport sends every request to a test server instead of
// api.hunter.io, so the test runs without an API key.
type redirectTransport struct {
	target *url.URL
}

func (rt redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	out := req.Clone(req.Context())
	out.URL.Scheme, out.URL.Host = rt.target.Scheme, rt.target.Host
	return http.DefaultTransport.RoundTrip(out)
}

func TestClient_FindEmailVerification(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":{"email":"dustin@asana.com","score":97,"verification":{"date":"2024-01-15","status":"valid"}}}`))
	}))
	defer srv.Close()
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	stubClient := New("test-key", &http.Client{Transport: redirectTransport{target: target}})

	results, err := stubClient.FindEmail(Params{
		"domain":     "asana.com",
		"first_name": "Dustin",
		"last_name":  "Moskovitz",
	})
	if err != nil {
		t.Fatal(err)
	}
	if results.Data.Verification.Status != "valid" {
		t.Errorf("verification status = %q, want %q", results.Data.Verification.Status, "valid")
	}
	if results.Data.Verification.Date != "2024-01-15" {
		t.Errorf("verification date = %q, want %q", results.Data.Verification.Date, "2024-01-15")
	}
}

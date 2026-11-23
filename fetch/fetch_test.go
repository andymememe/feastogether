package fetch_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"feastogether/config"
	"feastogether/fetch"
)

func TestClientPost(t *testing.T) {
	var (
		gotMethod  string
		gotAuth    string
		gotAct     string
		gotCookie  string
		gotContent string
		gotBody    []byte
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotAuth = r.Header.Get("Authorization")
		gotAct = r.Header.Get("act")
		gotCookie = r.Header.Get("Cookie")
		gotContent = r.Header.Get("Content-Type")

		var err error
		gotBody, err = io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"statusCode":1000}`))
	}))
	defer srv.Close()

	user := config.User{
		Account:      "0912341234",
		GA:           "GA1.1.111",
		GA9PQXQP3QD6: "GS1.1.222",
	}

	payload, err := json.Marshal(map[string]any{
		"storeId":     "S2212290010",
		"mealPeriod":  "dinner",
		"peopleCount": 2,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	c := fetch.NewClient(srv.Client())
	resp, err := c.Post(context.Background(), srv.URL, payload, user, "test-token")
	if err != nil {
		t.Fatalf("Post() unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("Method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-token")
	}
	if gotAct != user.Account {
		t.Errorf("act = %q, want %q", gotAct, user.Account)
	}
	wantCookie := "_ga=GA1.1.111; _ga_9PQXQP3QD6=GS1.1.222"
	if gotCookie != wantCookie {
		t.Errorf("Cookie = %q, want %q", gotCookie, wantCookie)
	}
	if gotContent != "application/json" {
		t.Errorf("Content-Type = %q, want %q", gotContent, "application/json")
	}
	if string(gotBody) != string(payload) {
		t.Errorf("Body = %s, want %s", gotBody, payload)
	}
}

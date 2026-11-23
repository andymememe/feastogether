package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"feastogether/client"
	"feastogether/config"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *client.Client) {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	user := config.User{
		Account:  "0912341234",
		Password: "secret",
	}
	c := client.New(user, client.WithBaseURL(srv.URL), client.WithHTTPClient(srv.Client()))
	return srv, c
}

func TestGetToken(t *testing.T) {
	_, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var req client.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Act != "0912341234" || req.Pwd != "secret" {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		resp := client.Response{
			StatusCode: 1000,
			Result: client.Result{
				CustomerLoginResp: client.CustomerLoginResp{Token: "mock-token"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	token, err := c.GetToken(context.Background())
	if err != nil {
		t.Fatalf("GetToken() unexpected error: %v", err)
	}
	if token != "mock-token" {
		t.Errorf("GetToken() = %q, want %q", token, "mock-token")
	}
}

func TestGetToken_APIError(t *testing.T) {
	_, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		resp := client.Response{
			StatusCode: 2001,
			Result:     client.Result{Msg: "invalid password"},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	if _, err := c.GetToken(context.Background()); err == nil {
		t.Fatal("GetToken() expected error for non-1000 statusCode, got nil")
	}
}

func TestGetSVG(t *testing.T) {
	_, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		resp := client.SVGResponse{
			StatusCode: 1000,
			Result: client.SVGResult{
				Code: "code-123",
				SVG:  "<svg></svg>",
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	got, err := c.GetSVG(context.Background(), "mock-token")
	if err != nil {
		t.Fatalf("GetSVG() unexpected error: %v", err)
	}
	if got.Result.Code != "code-123" || got.Result.SVG != "<svg></svg>" {
		t.Errorf("GetSVG() = %+v, want code=code-123 svg=<svg></svg>", got.Result)
	}
}

func TestSaveSeats(t *testing.T) {
	_, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var req client.SaveSeatsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.SVGCode != "code-123" || req.ScgVerifyStr != "ABCD" {
			http.Error(w, "invalid svg verification", http.StatusBadRequest)
			return
		}

		resp := client.Response{
			StatusCode: 1000,
			Result:     client.Result{ExpirationTime: "2026-01-01 12:00:00"},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	restaurant := config.Restaurant{
		StoreID:     "S2212290001",
		PeopleCount: 2,
		MealPeriod:  "lunch",
		MealDate:    "2026-01-01",
		MealTime:    "11:30",
	}

	exp, err := c.SaveSeats(context.Background(), "mock-token", restaurant, "code-123", "ABCD")
	if err != nil {
		t.Fatalf("SaveSeats() unexpected error: %v", err)
	}
	if exp != "2026-01-01 12:00:00" {
		t.Errorf("SaveSeats() = %q, want %q", exp, "2026-01-01 12:00:00")
	}
}

func TestSaveBooking(t *testing.T) {
	_, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var req client.BookingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Adult != 2 || len(req.ChargeList) != 2 {
			http.Error(w, "invalid booking payload", http.StatusBadRequest)
			return
		}

		resp := client.Response{
			StatusCode: 1000,
			Message:    "booking confirmed",
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	restaurant := config.Restaurant{
		StoreID:     "S2212290001",
		PeopleCount: 2,
		MealPeriod:  "lunch",
		MealDate:    "2026-01-01",
		MealTime:    "11:30",
	}

	msg, err := c.SaveBooking(context.Background(), "mock-token", restaurant)
	if err != nil {
		t.Fatalf("SaveBooking() unexpected error: %v", err)
	}
	if msg != "booking confirmed" {
		t.Errorf("SaveBooking() = %q, want %q", msg, "booking confirmed")
	}
}

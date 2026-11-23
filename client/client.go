package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"feastogether/config"
	"feastogether/fetch"
)

const (
	defaultBaseURL = "https://www.feastogether.com.tw"

	loginPath     = "/api/994f5388-d001-4ca4-a7b1-72750d4211cf/custSignIn"
	faSVGPath     = "/api/994f5388-d001-4ca4-a7b1-72750d4211cf/get2FASvgByBrand"
	saveSeatsPath = "/api/booking/saveSeats"
	bookingPath   = "/api/booking/booking"

	statusCodeOK = 1000

	defaultBrandID      = "BR00008"
	defaultZked         = "1j6ul4y94ejru6xk7vu4vu4"
	defaultStoreCode    = "NTBQ"
	defaultRedirectType = "iEat_card"
	defaultYuuu         = "892389djdj883831445"

	chargeSeqAdult = 201
	chargeSeqChild = 202
)

var mealSeqByTime = map[string]int{
	"11:30": 1,
	"12:30": 1,
	"14:30": 3,
	"17:30": 4,
	"18:00": 4,
	"18:30": 4,
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL (useful for testing).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithHTTPClient sets a custom http.Client for outgoing requests.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.fetcher = fetch.NewClient(httpClient)
	}
}

// Client communicates with the Feastogether booking API.
type Client struct {
	baseURL string
	user    config.User
	fetcher *fetch.Client
}

// New creates a new Feastogether API Client for the given user.
func New(user config.User, opts ...Option) *Client {
	c := &Client{
		baseURL: defaultBaseURL,
		user:    user,
		fetcher: fetch.NewClient(nil),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// GetToken authenticates with the API and returns a bearer token.
func (c *Client) GetToken(ctx context.Context) (string, error) {
	req := LoginRequest{
		Act:               c.user.Account,
		Pwd:               c.user.Password,
		MemberAccessToken: "",
	}

	var resp Response
	if err := c.postJSON(ctx, loginPath, "", req, &resp); err != nil {
		return "", fmt.Errorf("login request: %w", err)
	}
	if resp.StatusCode != statusCodeOK {
		return "", fmt.Errorf("login failed (status %d): %s", resp.StatusCode, resp.Result.Msg)
	}
	if resp.Result.CustomerLoginResp.Token == "" {
		return "", fmt.Errorf("login succeeded but returned empty token")
	}

	return resp.Result.CustomerLoginResp.Token, nil
}

// GetSVG fetches a 2FA verification SVG and its associated code.
func (c *Client) GetSVG(ctx context.Context, token string) (*SVGResponse, error) {
	req := struct {
		BrandID string `json:"brandId"`
	}{
		BrandID: defaultBrandID,
	}

	var resp SVGResponse
	if err := c.postJSON(ctx, faSVGPath, token, req, &resp); err != nil {
		return nil, fmt.Errorf("get svg request: %w", err)
	}
	if resp.StatusCode != statusCodeOK {
		return nil, fmt.Errorf("get svg failed (status %d): %s", resp.StatusCode, resp.Message)
	}

	return &resp, nil
}

// SaveSeats holds seats for the configured restaurant using the verified SVG code
// and returns the seat-hold expiration time.
func (c *Client) SaveSeats(ctx context.Context, token string, restaurant config.Restaurant, svgCode, verifyCode string) (string, error) {
	req := SaveSeatsRequest{
		StoreID:      restaurant.StoreID,
		PeopleCount:  restaurant.PeopleCount,
		MealPeriod:   restaurant.MealPeriod,
		MealDate:     restaurant.MealDate,
		MealTime:     restaurant.MealTime,
		MealSeq:      mealSeqByTime[restaurant.MealTime],
		Zked:         defaultZked,
		SVGCode:      svgCode,
		ScgVerifyStr: verifyCode,
	}

	var resp Response
	if err := c.postJSON(ctx, saveSeatsPath, token, req, &resp); err != nil {
		return "", fmt.Errorf("save seats request: %w", err)
	}
	if resp.StatusCode != statusCodeOK {
		return "", fmt.Errorf("save seats failed (status %d): %s", resp.StatusCode, resp.Result.Msg)
	}

	return resp.Result.ExpirationTime, nil
}

// SaveBooking confirms the reservation and returns the server response message.
func (c *Client) SaveBooking(ctx context.Context, token string, restaurant config.Restaurant) (string, error) {
	req := BookingRequest{
		StoreID:     restaurant.StoreID,
		MealPeriod:  restaurant.MealPeriod,
		MealDate:    restaurant.MealDate,
		MealTime:    restaurant.MealTime,
		MealPurpose: "",
		MealSeq:     mealSeqByTime[restaurant.MealTime],
		Special:     0,
		ChildSeat:   0,
		Adult:       restaurant.PeopleCount,
		Child:       0,
		ChargeList: []ChargeItem{
			{Seq: chargeSeqAdult, Count: restaurant.PeopleCount},
			{Seq: chargeSeqChild, Count: 0},
		},
		StoreCode:    defaultStoreCode,
		RedirectType: defaultRedirectType,
		Domain:       defaultBaseURL,
		PathFir:      "booking",
		PathSec:      "result",
		Yuuu:         defaultYuuu,
	}

	var resp Response
	if err := c.postJSON(ctx, bookingPath, token, req, &resp); err != nil {
		return "", fmt.Errorf("save booking request: %w", err)
	}
	if resp.StatusCode != statusCodeOK {
		return "", fmt.Errorf("save booking failed (status %d): %s", resp.StatusCode, resp.Result.Msg)
	}

	return resp.Message, nil
}

func (c *Client) postJSON(ctx context.Context, path, token string, reqBody, respBody any) error {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.fetcher.Post(ctx, c.baseURL+path, payload, c.user, token)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("unexpected http status: %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(respBody); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

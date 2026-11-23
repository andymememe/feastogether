package client

// LoginRequest is the payload for the customer sign-in endpoint.
type LoginRequest struct {
	Act               string `json:"act"`
	Pwd               string `json:"pwd"`
	MemberAccessToken string `json:"memberAccessToken"`
}

// CustomerLoginResp contains customer profile details and the auth token.
type CustomerLoginResp struct {
	Address     string `json:"address"`
	Area        string `json:"area"`
	BirthDay    string `json:"birthDay"`
	BirthMonth  string `json:"birthMonth"`
	BirthYear   string `json:"birthYear"`
	City        string `json:"city"`
	Email       string `json:"email"`
	Gender      string `json:"gender"`
	MemberShip  string `json:"memberShip"`
	Name        string `json:"name"`
	PhoneNumber string `json:"phoneNumber"`
	Token       string `json:"token"`
}

// Result represents the result field of standard API responses.
type Result struct {
	// Login fields.
	ACT               string            `json:"_ACT"`
	P                 string            `json:"_P"`
	CustomerLoginResp CustomerLoginResp `json:"customerLoginResp"`

	// SaveSeats fields.
	ExpirationTime string `json:"expirationTime"`

	// Booking fields.
	BookingID    string `json:"bookingId"`
	BookingState string `json:"bookingState"`
	BrandName    string `json:"brandName"`
	ExpireTime   string `json:"expireTime"`
	MealDate     string `json:"mealDate"`
	MealPeriod   string `json:"mealPeriod"`
	MealTime     string `json:"mealTime"`
	PaymentState string `json:"paymentState"`
	StoreName    string `json:"storeName"`

	// Error message when statusCode != 1000.
	Msg string `json:"msg"`
}

// Response is the common envelope returned by Feastogether APIs.
type Response struct {
	Message    string `json:"message"`
	Result     Result `json:"result"`
	StatusCode int    `json:"statusCode"`
	Timestamp  string `json:"timestamp"`
	Path       string `json:"path"`
}

// SaveSeatsRequest is the payload for reserving seats with CAPTCHA verification.
type SaveSeatsRequest struct {
	StoreID      string `json:"storeId"`
	PeopleCount  int    `json:"peopleCount"`
	MealPeriod   string `json:"mealPeriod"`
	MealSeq      int    `json:"mealSeq"`
	MealDate     string `json:"mealDate"`
	MealTime     string `json:"mealTime"`
	Zked         string `json:"zked"`
	SVGCode      string `json:"svgCode"`
	ScgVerifyStr string `json:"scgVerifyStr"`
}

// ChargeItem represents a single charge category (e.g., adult or child) in a booking.
type ChargeItem struct {
	Seq   int `json:"seq"`
	Count int `json:"count"`
}

// BookingRequest is the payload for confirming a reservation.
type BookingRequest struct {
	StoreID      string       `json:"storeId"`
	MealDate     string       `json:"mealDate"`
	MealPurpose  string       `json:"mealPurpose"`
	MealSeq      int          `json:"mealSeq"`
	MealTime     string       `json:"mealTime"`
	MealPeriod   string       `json:"mealPeriod"`
	Special      int          `json:"special"`
	ChildSeat    int          `json:"childSeat"`
	Adult        int          `json:"adult"`
	Child        int          `json:"child"`
	ChargeList   []ChargeItem `json:"chargeList"`
	StoreCode    string       `json:"storeCode"`
	RedirectType string       `json:"redirectType"`
	Domain       string       `json:"domain"`
	PathFir      string       `json:"pathFir"`
	PathSec      string       `json:"pathSec"`
	Yuuu         string       `json:"yuuu"`
}

// SVGResult holds the verification code and inline SVG markup.
type SVGResult struct {
	Code string `json:"code"`
	SVG  string `json:"svg"`
}

// SVGResponse is the response envelope for the 2FA SVG endpoint.
type SVGResponse struct {
	StatusCode int       `json:"statusCode"`
	Timestamp  string    `json:"timestamp"`
	Message    string    `json:"message"`
	Result     SVGResult `json:"result"`
}

package main

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"feastogether/client"
	"feastogether/config"
)

const (
	defaultAddr       = ":8080"
	readHeaderTimeout = 10 * time.Second
	startupTimeout    = 15 * time.Second
)

type verifyRequest struct {
	Verify string `json:"verify" binding:"required"`
}

type server struct {
	cfg       *config.Config
	apiClient *client.Client
	token     string

	mu      sync.RWMutex
	svgCode string
}

func (s *server) handleIndex(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{})
}

func (s *server) handleGetSVG(c *gin.Context) {
	data, err := s.apiClient.GetSVG(c.Request.Context(), s.token)
	if err != nil {
		log.Printf("get svg: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch verification svg"})
		return
	}

	s.mu.Lock()
	s.svgCode = data.Result.Code
	s.mu.Unlock()

	c.Data(http.StatusOK, "image/svg+xml", []byte(data.Result.SVG))
}

func (s *server) handleSubmitSVG(c *gin.Context) {
	var req verifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid verification payload"})
		return
	}

	s.mu.RLock()
	svgCode := s.svgCode
	s.mu.RUnlock()

	ctx := c.Request.Context()
	log.Println("executing seat reservation")

	expirationTime, err := s.apiClient.SaveSeats(ctx, s.token, s.cfg.Restaurant, svgCode, req.Verify)
	if err != nil {
		log.Printf("save seats: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to save seats"})
		return
	}
	if expirationTime == "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "empty seat expiration time"})
		return
	}

	bookingToken, err := s.apiClient.GetToken(ctx)
	if err != nil {
		log.Printf("refresh token: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to refresh auth token"})
		return
	}

	msg, err := s.apiClient.SaveBooking(ctx, bookingToken, s.cfg.Restaurant)
	if err != nil {
		log.Printf("save booking: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to confirm booking"})
		return
	}

	log.Println(msg)
	c.JSON(http.StatusOK, gin.H{"message": msg})
}

func main() {
	cfg, err := config.Load(".")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	apiClient := client.New(cfg.User)

	ctx, cancel := context.WithTimeout(context.Background(), startupTimeout)
	token, err := apiClient.GetToken(ctx)
	cancel()
	if err != nil {
		log.Fatalf("get initial token: %v", err)
	}

	srv := &server{
		cfg:       cfg,
		apiClient: apiClient,
		token:     token,
	}

	router := gin.Default()
	router.LoadHTMLGlob("templates/*")
	router.GET("/", srv.handleIndex)
	router.GET("/svg", srv.handleGetSVG)
	router.POST("/svg", srv.handleSubmitSVG)

	httpServer := &http.Server{
		Addr:              defaultAddr,
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	// "github.com/go-redis/redis/v8"
	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"github.com/pixelcodekky/routingapi/handler/mapcontroller"
)

var ctx = context.Background()
var redisClient *redis.Client

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// IMPORTANT: In a production environment, you should replace this with
		// a check against allowed origins (e.g., your frontend domain)
		// For development, we allow all origins.
		return true // Allow all origins for simplicity, adjust as needed
	},
}

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file:", err)
	}
	mapcontroller.Mapbox_Geocoding_API_URL = os.Getenv("MAPBOX_GEOCODING_URL")
	mapcontroller.Mapbox_DIRECTION_API_URL = os.Getenv("MAPBOX_DIRECTIONS_API_URL")
	mapcontroller.MapboxAccessToken = os.Getenv("MAPBOX_ACCESS_TOKEN")
	if mapcontroller.MapboxAccessToken == "" {
		log.Println("MAPBOX_ACCESS_TOKEN environment variable is not set.")
	}

	// Initialize Redis client
	redisURL := os.Getenv("REDIS_SERVER_URL")
	if redisURL == "" {
		redisURL = "redis-server:6379" // Default Redis URL
	}

	redisClient = redis.NewClient(&redis.Options{
		Addr: redisURL,
		DB:   0, // use default DB
	})

	_, err = redisClient.Ping(ctx).Result()
	if err != nil {
		log.Println("Error connecting to Redis:", err)
	} else {
		log.Println("Connected to Redis successfully")
	}
}

func main() {

	// router := mux.NewRouter()

	// router.HandleFunc("/api/v1/health", mapcontroller.HealthCheckHandler).Methods("GET")
	// router.HandleFunc("/api/v1/geocode", mapcontroller.DirectionsHandler).Methods("GET")
	// router.HandleFunc("/api/v1/directions", mapcontroller.DirectionsHandler).Methods("GET")
	// router.HandleFunc("/api/v1/info", mapcontroller.InfoHandler).Methods("GET")

	gin.SetMode(gin.DebugMode) // Set Gin to release mode for production
	router := gin.Default()

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{
		"http://localhost:5173",
		"http://localhost:5000",
	}
	corsConfig.AllowMethods = []string{"GET", "POST", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Content-Type", "Authorization"}
	corsConfig.AllowCredentials = true

	router.Use(cors.New(corsConfig))

	router.GET("/api/v1/health", mapcontroller.HealthCheckHandler)
	router.GET("/api/v1/geocode", mapcontroller.GeocodeHandler)
	router.GET("/api/v1/directions", mapcontroller.DirectionsHandler)
	router.GET("/api/v1/info", mapcontroller.InfoHandler)

	router.POST("/api/v1/driver/location", func(c *gin.Context) {
		mapcontroller.DriverLocationUpdateHandler(c, ctx, redisClient)
	})
	//frontend can use this endpoint to get the driver location
	router.GET("/api/v1/order/:orderID/tracking", func(c *gin.Context) {
		mapcontroller.OrderTrackingWebSocketHandler(c, ctx, redisClient, upgrader)
	})

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Println("Starting server on port:", port)
	//log.Fatal(http.ListenAndServe(": "+port, router))

	router.Run(":" + port) // Use Gin's Run method to start the server
}

package mapcontroller

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/pixelcodekky/routingapi/models/geocoding"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

// for public use Capitalized names
var Mapbox_DIRECTION_API_URL string
var MapboxAccessToken string
var Mapbox_Geocoding_API_URL string

type LocalGeoService struct {
	geoService *geocoding.GeoService
}

func HealthCheckHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}

func GeocodeHandler(c *gin.Context) {
	address := c.Query("address")
	if address == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Address parameter is required",
		})
		return
	}

	coords, err := forwardGeocode(address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error geocoding address: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, coords)
}

func InfoHandler(c *gin.Context) {
	response := gin.H{
		"service": "Routing API",
		"version": "1.0.0",
		"author":  "PixelFood Team",
	}
	c.JSON(200, response)
}

func DirectionsHandler(c *gin.Context) {

	startLonStr := c.Query("start_lon")
	startLatStr := c.Query("start_lat")
	endLonStr := c.Query("end_lon")
	endLatStr := c.Query("end_lat")

	log.Println("Received request for directions with parameters: ",
		"start_lon=", startLonStr,
		" start_lat=", startLatStr,
		" end_lon=", endLonStr,
		" end_lat=", endLatStr)

	if startLonStr == "" || startLatStr == "" || endLonStr == "" || endLatStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "start_lon, start_lat, end_lon, and end_lat parameters are required",
		})
		return
	}

	startLon, err := strconv.ParseFloat(startLonStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_lon: " + err.Error()})
		return
	}

	startLat, err := strconv.ParseFloat(startLatStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_lat: " + err.Error()})
		return
	}

	endLon, err := strconv.ParseFloat(endLonStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_lon: " + err.Error()})
		return
	}

	endLat, err := strconv.ParseFloat(endLatStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_lat: " + err.Error()})
		return
	}

	rout, err := getDirections(startLon, startLat, endLon, endLat)
	if err != nil {
		log.Printf("Error getting directions: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error getting directions: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, rout)
}

func DriverLocationUpdateHandler(c *gin.Context, ctx context.Context, redisClient *redis.Client) {
	var driverLoc geocoding.DriverLocation

	// Bind JSON from request body to struct
	if err := c.ShouldBindJSON(&driverLoc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Error decoding request body: %v", err),
		})
		return
	}

	// TODO: Validate driver Auth here

	// Convert to JSON
	locationJSON, err := json.Marshal(driverLoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error marshalling driver location: %v", err),
		})
		return
	}

	// Store in Redis
	locationKey := fmt.Sprintf("order:%s:location", driverLoc.OrderID)
	if err := redisClient.Publish(ctx, locationKey, locationJSON).Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error storing driver location in Redis: %v", err),
		})
		return
	}

	// return success response
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Driver location updated successfully",
	})
}

func OrderTrackingWebSocketHandler(c *gin.Context, ctx context.Context, redisClient *redis.Client, upgrader websocket.Upgrader) {
	// Extract the orderID from the URL path variables
	log.Println("OrderTrackingWebSocketHandler called")
	orderID := c.Param("orderID")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "orderID parameter is required",
		})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Error upgrading connection to WebSocket: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error upgrading connection to WebSocket: %v", err),
		})
		return
	}

	defer conn.Close() // Ensure the connection is closed when done

	channelName := fmt.Sprintf("order:%s:location", orderID)
	pubsub := redisClient.Subscribe(ctx, channelName)

	defer pubsub.Close() // Ensure the subscription is closed when done

	ch := pubsub.Channel()

	lastLocation, err := redisClient.Get(ctx, channelName).Result()
	if err == nil {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(lastLocation)); err != nil {
			log.Printf("Error sending last location to WebSocket: %v\n", err)
			return
		}
		log.Printf("Sent last location to WebSocket for order %s: %s\n", orderID, lastLocation)
	} else if err != redis.Nil {
		log.Printf("Error retrieving last location from Redis: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error retrieving last location from Redis: %v", err),
		})
		return
	}
	log.Printf("Subscribed to Redis channel: %s\n", channelName)
	log.Printf("Start waiting for messages on channel: %s\n", channelName)
	//listen for redis messages
	for {
		select {
		case msg := <-ch:
			// Handle incoming messages from Redis
			log.Printf("Received message from Redis: %s\n", msg.Payload)
			//Send payload to Client
			if err := conn.WriteMessage(websocket.TextMessage, []byte(msg.Payload)); err != nil {
				log.Printf("Error sending message to WebSocket: %v\n", err)
				return
			}
			log.Printf("Sent message to WebSocket: %s\n", fmt.Sprint(websocket.TextMessage))
		case <-c.Request.Context().Done():
			// Handle context cancellation (e.g., client disconnects)
			log.Println("WebSocket connection closed by client")
			conn.Close()
			return
		case <-ctx.Done():
			// Handle context cancellation (e.g., server shutdown)
			log.Println("Server context cancelled, closing WebSocket connection")
			conn.Close()
			return
		}
	}

}

// internal functions for geocoding and directions
func forwardGeocode(address string) (geocoding.FeatureCollection, error) {
	endpoint := fmt.Sprintf("%sforward?", Mapbox_Geocoding_API_URL)

	req, err := http.NewRequest("GET", endpoint, nil)

	if err != nil {
		return geocoding.FeatureCollection{}, fmt.Errorf("error creating request: %v", err)
	}

	q := req.URL.Query()
	q.Set("access_token", MapboxAccessToken)
	q.Set("q", address)
	q.Set("limit", "5") // Limit to 1 result
	q.Set("Country", "sg")
	q.Set("type", "postcode,address,secondary_address,street")

	req.URL.RawQuery = q.Encode()
	//log.Println("Mapbox Geocoding API Request URL:", req.URL.String())
	res, err := http.DefaultClient.Do(req) // Send the request
	if err != nil {
		return geocoding.FeatureCollection{}, fmt.Errorf("error send request to mapbox: %v", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(res.Body)
		return geocoding.FeatureCollection{}, fmt.Errorf("mapbox geocoding api returned status %d: %s", res.StatusCode, string(bodyBytes))
	}

	var featuresCollections geocoding.FeatureCollection

	//log.Println(res.Body)

	bodyBytes, err := io.ReadAll(res.Body)
	bodyString := string(bodyBytes)

	// if err := json.NewDecoder(res.Body).Decode(&geoResponse); err != nil {
	// 	return geocoding.Coordinates{}, fmt.Errorf("error decoding response: %v", err)
	// }

	//log.Println(bodyString)

	err = json.Unmarshal([]byte(bodyString), &featuresCollections)

	if err != nil {
		return geocoding.FeatureCollection{}, fmt.Errorf("error unmarshalling response: %v", err)
	}

	// fmt.Println("Successfully read response body:")
	// fmt.Println(bodyString)

	//fmt.Println("Successfully load body to geoResponse model:")
	//fmt.Println(featuresCollections)

	// if len(geoResponse.Features) > 0 {
	// 	center := geoResponse.Features[0].Center
	// 	return geocoding.Coordinates{Longitude: center[0], Latitude: center[1]}, nil
	// }

	return featuresCollections, nil
}

func getDirections(startLon, startLat, endLon, endLat float64) (geocoding.DirectionResponse, error) {
	coordinates := fmt.Sprintf("%.6f,%.6f;%.6f,%.6f", startLon, startLat, endLon, endLat)

	//fmt.Printf("Coordinates for Mapbox Directions API: %s\n", coordinates)

	endpoint := fmt.Sprintf("%s/mapbox/driving/%s", Mapbox_DIRECTION_API_URL, url.PathEscape(coordinates))

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return geocoding.DirectionResponse{}, fmt.Errorf("error creating request: %v", err)
	}

	q := req.URL.Query()
	q.Set("alternatives", "true") // Include alternative routes
	q.Set("geometries", "geojson")
	q.Set("overview", "full")
	q.Set("steps", "false") // Set to false to not include steps in the response
	q.Set("access_token", MapboxAccessToken)
	req.URL.RawQuery = q.Encode()

	//log.Println("Mapbox Directions API Request URL:", req.URL.String())

	res, err := http.DefaultClient.Do(req) //Send the request
	if err != nil {
		return geocoding.DirectionResponse{}, fmt.Errorf("error sending request to Mapbox: %v", err)
	}

	defer res.Body.Close() // Close the response body

	if res.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(res.Body)
		return geocoding.DirectionResponse{}, fmt.Errorf("mapbox directions api returned status %d: %s", res.StatusCode, string(bodyBytes))
	}

	var dirResponse geocoding.DirectionResponse
	if err := json.NewDecoder(res.Body).Decode(&dirResponse); err != nil {
		return geocoding.DirectionResponse{}, fmt.Errorf("error decoding response: %v", err)
	}

	return dirResponse, nil

}

func UpdateRiderLocation(ctx context.Context, rdb *redis.Client, riderID string, lon, lat float64) error {
	err := rdb.GeoAdd(ctx, "riders:online", &redis.GeoLocation{
		Name:      riderID,
		Longitude: lon,
		Latitude:  lat,
	}).Err()

	return err
}

func GetNearbyRiders(ctx context.Context, rdb *redis.Client, lon, lat float64, radius float64) ([]redis.GeoLocation, error) {
	result, err := rdb.GeoSearchLocation(ctx, "riders:online", &redis.GeoSearchLocationQuery{
		GeoSearchQuery: redis.GeoSearchQuery{
			Latitude:  lat,
			Longitude: lon,
			Radius:    radius,
			Count:     5,
			Sort:      "ASC",
		},
		WithCoord: true,
	}).Result()

	if err != nil {
		return nil, err
	}

	return result, nil
}

func RemoveRider(ctx context.Context, rdb *redis.Client, riderId string) error {
	err := rdb.ZRem(ctx, "riders:online", riderId).Err()
	return err
}

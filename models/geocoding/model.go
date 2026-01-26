package geocoding

import "github.com/redis/go-redis/v9"

type Coordinates struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

func IsValidCoordinate(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// FeatureCollection represents the top-level structure of the Mapbox Geocoding API response.
type FeatureCollection struct {
	Type        string    `json:"type"`
	Features    []Feature `json:"features"`
	Attribution string    `json:"attribution"`
	Query       []string  `json:"query,omitempty"` // Added query field, which was in the example JSON but not provided in the user's raw string
}

// Feature represents a single geographic feature within the collection.
type Feature struct {
	Type       string            `json:"type"`
	ID         string            `json:"id"`
	Geometry   Geometry          `json:"geometry"`
	Properties FeatureProperties `json:"properties"`
	// PlaceType is an array of strings, e.g., ["address", "locality"]
	PlaceType []string  `json:"place_type,omitempty"`
	Relevance float64   `json:"relevance,omitempty"`
	Text      string    `json:"text,omitempty"`
	PlaceName string    `json:"place_name,omitempty"`
	Bbox      []float64 `json:"bbox,omitempty"`
	Center    []float64 `json:"center,omitempty"` // Note: Mapbox typically uses [longitude, latitude] for coordinates
	Context   []Context `json:"context,omitempty"`
}

// Geometry represents the geographical shape of the feature.
// type Geometry struct {
// 	Type        string    `json:"type"`
// 	Coordinates []float64 `json:"coordinates"` // Note: Mapbox typically uses [longitude, latitude] for coordinates
// }

// FeatureProperties holds various attributes of the feature.
type FeatureProperties struct {
	MapboxID       string              `json:"mapbox_id"`
	FeatureType    string              `json:"feature_type"`
	FullAddress    string              `json:"full_address"`
	Name           string              `json:"name"`
	NamePreferred  string              `json:"name_preferred"`
	Coordinates    PropertyCoordinates `json:"coordinates"`
	PlaceFormatted string              `json:"place_formatted"`
	Bbox           []float64           `json:"bbox"` // Bounding box for the feature
	Context        PropertyContext     `json:"context"`
	Accuracy       string              `json:"accuracy,omitempty"` // e.g., "rooftop", might be present for address features
}

// PropertyCoordinates represents the longitude and latitude within the properties.
type PropertyCoordinates struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

// PropertyContext holds contextual information about the feature's location.
type PropertyContext struct {
	Region   *RegionContext   `json:"region,omitempty"`
	Place    *PlaceContext    `json:"place,omitempty"`
	Country  *CountryContext  `json:"country,omitempty"`
	Locality *LocalityContext `json:"locality,omitempty"`
	District *DistrictContext `json:"district,omitempty"` // e.g., Phelps County in Clementine, Missouri
}

// General struct for context elements like Region, Place, Country, Locality, District
type ContextElement struct {
	MapboxID          string `json:"mapbox_id"`
	Name              string `json:"name"`
	WikidataID        string `json:"wikidata_id,omitempty"`
	ShortCode         string `json:"short_code,omitempty"`
	RegionCode        string `json:"region_code,omitempty"`
	RegionCodeFull    string `json:"region_code_full,omitempty"`
	CountryCode       string `json:"country_code,omitempty"`
	CountryCodeAlpha3 string `json:"country_code_alpha_3,omitempty"`
}

// Specific context structs, embedding the general ContextElement
// This makes it clearer which type of context each field represents while reusing common fields.
type RegionContext struct {
	ContextElement
	Alternate *AlternateRegionContext `json:"alternate,omitempty"` // For regions with an alternate representation
}

type PlaceContext struct {
	ContextElement
}

type CountryContext struct {
	ContextElement
}

type LocalityContext struct {
	ContextElement
}

type DistrictContext struct {
	ContextElement
}

// AlternateRegionContext for the 'alternate' field within a region context.
type AlternateRegionContext struct {
	MapboxID       string `json:"mapbox_id"`
	Name           string `json:"name"`
	WikidataID     string `json:"wikidata_id,omitempty"`
	RegionCode     string `json:"region_code,omitempty"`
	RegionCodeFull string `json:"region_code_full,omitempty"`
}

// Context represents an individual context object within the 'context' array of a Feature.
// Note: This is different from `PropertyContext` which is a single object under `properties`.
// This `Context` type is for the array of context objects directly under the `Feature` struct.
type Context struct {
	ID          string `json:"id"`
	MapboxID    string `json:"mapbox_id"` // MapboxID can also be present directly here
	Text        string `json:"text"`
	Wikidata    string `json:"wikidata,omitempty"`
	ShortCode   string `json:"short_code,omitempty"`
	RegionCode  string `json:"region_code,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
	Name        string `json:"name,omitempty"` // Name can be here too
}

// type DirectionsResponse struct {
// 	Routes []struct {
// 		Duration   float64 `json:"duration"`
// 		Distance   float64 `json:"distance"`
// 		WeightName string  `json:"weight_name"`
// 		Weight     float64 `json:"weight"`
// 		Geometry   struct {
// 			Coordinates [][]float64 `json:"coordinates"`
// 		}
// 	} `json:"routes"`
// 	Code string `json:"code"` // "Ok" or "Error"
// 	UUID string `json:"uuid"` // Unique identifier for the request
// }

// /DirectionRessponse
type DirectionResponse struct {
	Routes    []Route    `json:"routes"`
	Waypoints []Waypoint `json:"waypoints"`
	Code      string     `json:"code"` // "Ok" or "Error"
	UUID      string     `json:"uuid"` // Unique identifier for the request
}

type Route struct {
	WeightName string        `json:"weight_name"` // e.g., "routability"
	Weight     float64       `json:"weight"`      // Total weight of the route
	Duration   float64       `json:"duration"`    // Total duration of the route in seconds
	Distance   float64       `json:"distance"`    // Total distance of the route in meters
	Legs       []Leg         `json:"legs"`        // Array of legs in the route
	Geometry   RouteGeometry `json:"geometry"`    // Geometry of the route
}

type Leg struct {
	ViaWaypoints []interface{} `json:"via_waypoints"` // empty array, no defined type
	Admins       []Admin       `json:"admins"`
	Weight       float64       `json:"weight"`
	Duration     float64       `json:"duration"`
	Steps        []interface{} `json:"steps"` // empty array, you can replace interface{} with a defined Step struct if steps exist
	Distance     float64       `json:"distance"`
	Summary      string        `json:"summary"`
}

type Admin struct {
	ISO3166Alpha3 string `json:"iso_3166_1_alpha3"`
	ISO3166Alpha1 string `json:"iso_3166_1"`
}

type Geometry struct {
	Coordinates []float64 `json:"coordinates"`
	Type        string    `json:"type"`
}

type RouteGeometry struct {
	Coordinates [][]float64 `json:"coordinates"`
	Type        string      `json:"type"`
}

type Waypoint struct {
	Distance float64   `json:"distance"`
	Name     string    `json:"name"`
	Location []float64 `json:"location"`
}

type DriverLocation struct {
	DriverID  string  `json:"driver_id"`
	OrderID   string  `json:"order_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type GeoService struct {
	client *redis.Client
}

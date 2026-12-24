package forecast

// Area is a place to show the weather of.
type Area struct {
	Name, Region string
	Lat, Lon     string // degrees, as the web address wants them
	Demo         *Scene // made-up weather, for places that don't exist
}

// Areas are the places to choose from: real ones, then the demos.
var Areas = []Area{
	{Name: "New York", Region: "New York, USA", Lat: "40.71", Lon: "-74.01"},
	{Name: "Chicago", Region: "Illinois, USA", Lat: "41.88", Lon: "-87.63"},
	{Name: "Denver", Region: "Colorado, USA", Lat: "39.74", Lon: "-104.99"},
	{Name: "Los Angeles", Region: "California, USA", Lat: "34.05", Lon: "-118.24"},
	{Name: "Seattle", Region: "Washington, USA", Lat: "47.61", Lon: "-122.33"},
	{Name: "Miami", Region: "Florida, USA", Lat: "25.76", Lon: "-80.19"},
	{Name: "Anchorage", Region: "Alaska, USA", Lat: "61.22", Lon: "-149.90"},
	{Name: "Honolulu", Region: "Hawaii, USA", Lat: "21.31", Lon: "-157.86"},
	{Name: "London", Region: "United Kingdom", Lat: "51.51", Lon: "-0.13"},
	{Name: "Reykjavik", Region: "Iceland", Lat: "64.15", Lon: "-21.94"},
	{Name: "Cairo", Region: "Egypt", Lat: "30.04", Lon: "31.24"},
	{Name: "Mumbai", Region: "India", Lat: "19.08", Lon: "72.88"},
	{Name: "Tokyo", Region: "Japan", Lat: "35.68", Lon: "139.69"},
	{Name: "Sydney", Region: "Australia", Lat: "-33.87", Lon: "151.21"},
	{Name: "Rio de Janeiro", Region: "Brazil", Lat: "-22.91", Lon: "-43.17"},

	{Name: "Weather Tour", Region: "Every kind of weather in turn", Demo: &Scene{Tour: true, Code: 2, Start: 13, High: 180, Low: 90, UV: 40, Wind: 120, Rain: 20}},
	{Name: "Sunny Shores", Region: "Clear, hot summer", Demo: &Scene{Code: 0, Start: 11, High: 318, Low: 214, UV: 95, Wind: 90}},
	{Name: "Starlight Ridge", Region: "Clear night", Demo: &Scene{Code: 0, Start: 22, High: 192, Low: 71, UV: 60, Wind: 45}},
	{Name: "Cloudberry Hills", Region: "Sun and clouds", Demo: &Scene{Code: 2, Start: 14, High: 223, Low: 128, UV: 55, Wind: 160, Rain: 10}},
	{Name: "Greywater", Region: "Overcast", Demo: &Scene{Code: 3, Start: 12, High: 144, Low: 92, UV: 15, Wind: 180, Rain: 30}},
	{Name: "Misty Hollow", Region: "Thick fog", Demo: &Scene{Code: 45, Start: 9, High: 96, Low: 41, UV: 8, Wind: 20, Rain: 15}},
	{Name: "Port Drizzle", Region: "Steady rain", Demo: &Scene{Code: 63, Start: 15, High: 137, Low: 98, UV: 10, Wind: 260, Rain: 95}},
	{Name: "Frostvale", Region: "Heavy snow", Demo: &Scene{Code: 75, Start: 10, High: -31, Low: -124, UV: 7, Wind: 140, Rain: 90}},
	{Name: "Thunder Mesa", Region: "Violent storms", Demo: &Scene{Code: 95, Start: 17, High: 271, Low: 186, UV: 35, Wind: 640, Rain: 85}},
}

// Find returns the number of the area with a name, or that of the tour.
func Find(name string) int {
	tour := 0
	for i := range Areas {
		if Areas[i].Name == name {
			return i
		}
		if d := Areas[i].Demo; d != nil && d.Tour {
			tour = i
		}
	}
	return tour
}

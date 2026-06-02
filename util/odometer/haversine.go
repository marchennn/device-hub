package odometer

import "math"

func Haversine(lat1, lon1, lat2, lon2 float64) int64 {
	const earthRadius = 6371.0 

	dLat := degreesToRadians(lat2 - lat1)
	dLon := degreesToRadians(lon2 - lon1)

	radLat1 := degreesToRadians(lat1)
	radLat2 := degreesToRadians(lat2)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(radLat1)*math.Cos(radLat2)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return int64(earthRadius * c) 
}

func degreesToRadians(deg float64) float64 {
	return deg * math.Pi / 180
}

package main

import (
	"math"
	"time"
)

const pricePerKm float64 = 10.0
const pricePerMinute float64 = 2.0

type TripParameters struct {
	Distance float64
	Duration float64
}

func CalculateBasePrice(t TripParameters) float64 {
	return t.Distance*pricePerKm + t.Duration*pricePerMinute
}

const (
	minPrice float64 = 99.0
	maxPrice float64 = 20000
)

func ApplyPriceLimits(price float64) float64 {
	if price > maxPrice {
		return maxPrice
	} else if price < minPrice {
		return minPrice
	}
	return price
}

func (c *PriceCalculator) CalculatePrice(trip TripParameters, now time.Time, weather WeatherData, lat, lng float64) float64 {
	base := CalculateBasePrice(trip)
	timeMult := GetTimeMultiplier(now)
	weatherMult := GetWeatherMultiplier(weather)
	trafficMult := GetTrafficMultiplier(c.TrafficClient.GetTrafficLevel(lat, lng))

	finalPrice := base * timeMult * weatherMult * trafficMult

	return ApplyPriceLimits(math.Round(finalPrice))
}

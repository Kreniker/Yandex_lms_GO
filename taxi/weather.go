package main
type WeatherCondition int

const (
    Clear WeatherCondition = iota // Ключевое слово iota присваивает каждой константе числовое значение по порядку (0, 1, 2, 3 и т.д.)
    Rain
    HeavyRain
    Snow
)

type WeatherData struct {
    Condition WeatherCondition
    WindSpeed int
}

func GetWeatherMultiplier(weather WeatherData) float64 {
	var res float64 = 1.0
	switch weather.Condition {
	case Rain:
		res += 0.125
	case HeavyRain:
		res += 0.2
	case Snow:
		res += 0.15
	}
	if weather.WindSpeed > 15 {
		res += 0.1
	}
	return res
}
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

var (
	errInvalidZipcode  = errors.New("invalid zipcode")
	errZipcodeNotFound = errors.New("can not find zipcode")
)

type Service struct {
	client           *http.Client
	viaCEPBaseURL    string
	geocodingBaseURL string
	weatherBaseURL   string
}

type TemperatureResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type viaCEPResponse struct {
	Localidade string          `json:"localidade"`
	UF         string          `json:"uf"`
	Estado     string          `json:"estado"`
	Erro       json.RawMessage `json:"erro"`
}

type geocodingResponse struct {
	Results []geocodingResult `json:"results"`
}

type geocodingResult struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Admin1    string  `json:"admin1"`
}

type weatherResponse struct {
	Current currentWeather `json:"current"`
}

type currentWeather struct {
	Temperature float64 `json:"temperature_2m"`
}

func NewService(client *http.Client, cfg Config) *Service {
	return &Service{
		client:           client,
		viaCEPBaseURL:    strings.TrimRight(cfg.ViaCEPBaseURL, "/"),
		geocodingBaseURL: strings.TrimRight(cfg.GeocodingBaseURL, "/"),
		weatherBaseURL:   strings.TrimRight(cfg.WeatherBaseURL, "/"),
	}
}

func (s *Service) GetWeatherByCEP(ctx context.Context, cep string) (TemperatureResponse, error) {
	if !isValidCEP(cep) {
		return TemperatureResponse{}, errInvalidZipcode
	}

	location, err := s.fetchLocation(ctx, cep)
	if err != nil {
		return TemperatureResponse{}, err
	}

	latitude, longitude, err := s.fetchCoordinates(ctx, location.Localidade, location.Estado)
	if err != nil {
		return TemperatureResponse{}, err
	}

	celsius, err := s.fetchTemperature(ctx, latitude, longitude)
	if err != nil {
		return TemperatureResponse{}, err
	}

	celsius = round(celsius)

	return TemperatureResponse{
		TempC: celsius,
		TempF: toFahrenheit(celsius),
		TempK: toKelvin(celsius),
	}, nil
}

func (s *Service) fetchLocation(ctx context.Context, cep string) (viaCEPResponse, error) {
	endpoint := fmt.Sprintf("%s/ws/%s/json/", s.viaCEPBaseURL, cep)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return viaCEPResponse{}, err
	}

	response, err := s.client.Do(request)
	if err != nil {
		return viaCEPResponse{}, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return viaCEPResponse{}, errZipcodeNotFound
	}

	var data viaCEPResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return viaCEPResponse{}, err
	}

	if hasZipcodeError(data.Erro) || strings.TrimSpace(data.Localidade) == "" {
		return viaCEPResponse{}, errZipcodeNotFound
	}

	return data, nil
}

func (s *Service) fetchCoordinates(ctx context.Context, city, state string) (float64, float64, error) {
	values := url.Values{}
	values.Set("name", city)
	values.Set("count", "10")
	values.Set("language", "pt")
	values.Set("countryCode", "BR")

	endpoint := s.geocodingBaseURL + "/v1/search?" + values.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, 0, err
	}

	response, err := s.client.Do(request)
	if err != nil {
		return 0, 0, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return 0, 0, errors.New("can not get coordinates")
	}

	var data geocodingResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return 0, 0, err
	}

	if len(data.Results) == 0 {
		return 0, 0, errors.New("can not get coordinates")
	}

	for _, result := range data.Results {
		if strings.EqualFold(strings.TrimSpace(result.Admin1), strings.TrimSpace(state)) {
			return result.Latitude, result.Longitude, nil
		}
	}

	return data.Results[0].Latitude, data.Results[0].Longitude, nil
}

func (s *Service) fetchTemperature(ctx context.Context, latitude, longitude float64) (float64, error) {
	values := url.Values{}
	values.Set("latitude", fmt.Sprintf("%.6f", latitude))
	values.Set("longitude", fmt.Sprintf("%.6f", longitude))
	values.Set("current", "temperature_2m")

	endpoint := s.weatherBaseURL + "/v1/forecast?" + values.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}

	response, err := s.client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return 0, errors.New("can not get weather")
	}

	var data weatherResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return 0, err
	}

	return data.Current.Temperature, nil
}

func isValidCEP(cep string) bool {
	if len(cep) != 8 {
		return false
	}

	for _, char := range cep {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

func hasZipcodeError(value json.RawMessage) bool {
	raw := strings.TrimSpace(string(value))
	return raw == "true" || raw == `"true"`
}

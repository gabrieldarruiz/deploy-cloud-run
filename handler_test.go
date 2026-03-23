package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWeatherHandlerSuccess(t *testing.T) {
	viaCEP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/01001000/json/" {
			t.Fatalf("unexpected viacep path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"localidade":"Sao Paulo","uf":"SP","estado":"Sao Paulo"}`))
	}))
	defer viaCEP.Close()

	geocoding := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/search" {
			t.Fatalf("unexpected geocoding path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("name") != "Sao Paulo" {
			t.Fatalf("unexpected city: %s", r.URL.Query().Get("name"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"latitude":-23.55052,"longitude":-46.633308,"admin1":"Sao Paulo"}]}`))
	}))
	defer geocoding.Close()

	weather := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/forecast" {
			t.Fatalf("unexpected weather path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"current":{"temperature_2m":28.5}}`))
	}))
	defer weather.Close()

	handler := newTestHandler(viaCEP.URL, geocoding.URL, weather.URL)

	request := httptest.NewRequest(http.MethodGet, "/weather?cep=01001000", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	expected := `{"temp_C":28.5,"temp_F":83.3,"temp_K":301.65}`
	body := strings.TrimSpace(recorder.Body.String())
	if body != expected {
		t.Fatalf("expected body %s, got %s", expected, body)
	}
}

func TestWeatherHandlerInvalidCEP(t *testing.T) {
	handler := newTestHandler("", "", "")

	request := httptest.NewRequest(http.MethodGet, "/weather?cep=123", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", recorder.Code)
	}

	if strings.TrimSpace(recorder.Body.String()) != errInvalidZipcode.Error() {
		t.Fatalf("expected invalid zipcode message, got %s", recorder.Body.String())
	}
}

func TestWeatherHandlerZipcodeNotFound(t *testing.T) {
	viaCEP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"erro":true}`))
	}))
	defer viaCEP.Close()

	handler := newTestHandler(viaCEP.URL, "http://example.com", "http://example.com")

	request := httptest.NewRequest(http.MethodGet, "/weather?cep=99999999", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}

	if strings.TrimSpace(recorder.Body.String()) != errZipcodeNotFound.Error() {
		t.Fatalf("expected can not find zipcode message, got %s", recorder.Body.String())
	}
}

func newTestHandler(viaCEPURL, geocodingURL, weatherURL string) http.Handler {
	cfg := Config{
		Port:             "8080",
		HTTPTimeout:      5,
		ViaCEPBaseURL:    viaCEPURL,
		GeocodingBaseURL: geocodingURL,
		WeatherBaseURL:   weatherURL,
	}
	client := &http.Client{}
	service := NewService(client, cfg)
	return NewHandler(service).routes()
}

package main

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	TeamID     = "XDMLH36W96"
	KeyID      = "ID875QQY7TPJ"
	ServiceID  = "com.rupeecom.weatherclient" // e.g. com.yourcompany.weatherclient
	PrivateKey = "AuthKey_875QQY7TPJ.p8"      // path to your .p8 file
)

func main() {
	http.HandleFunc("/weather", handleWeatherRequest)
	fmt.Println("🌍 Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleWeatherRequest(w http.ResponseWriter, r *http.Request) {
	lat := r.URL.Query().Get("lat")
	lon := r.URL.Query().Get("lon")

	if lat == "" || lon == "" {
		http.Error(w, "Missing lat or lon parameters", http.StatusBadRequest)
		return
	}

	token, err := generateJWT()
	if err != nil {
		log.Println("❌ JWT generation failed:", err)
		http.Error(w, fmt.Sprintf("JWT error: %v", err), http.StatusInternalServerError)
		return
	}

	apiURL := fmt.Sprintf("https://weatherkit.apple.com/api/v1/weather/en/%s/%s?dataSets=currentWeather", lat, lon)
	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		log.Println("❌ WeatherKit API request failed:", err)
		http.Error(w, fmt.Sprintf("Request error: %v", err), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)

	// Check status code to determine success
	if res.StatusCode == http.StatusOK {
		log.Println("✅ WeatherKit API call succeeded for", lat, lon)
	} else {
		log.Printf("❌ WeatherKit API call failed for %s,%s — Status: %d\n", lat, lon, res.StatusCode)
	}

	// Forward the WeatherKit response directly
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.StatusCode)
	w.Write(body)
}

func generateJWT() (string, error) {
	keyData, err := os.ReadFile(PrivateKey)
	if err != nil {
		return "", fmt.Errorf("failed to read private key: %v", err)
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return "", fmt.Errorf("failed to parse PEM block from private key")
	}

	parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse EC key: %v", err)
	}

	privateKey, ok := parsedKey.(*ecdsa.PrivateKey)
	if !ok {
		return "", fmt.Errorf("key is not ECDSA")
	}

	now := time.Now().UTC()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": TeamID,
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
		"sub": ServiceID,
	})
	token.Header["kid"] = KeyID
	token.Header["id"] = fmt.Sprintf("%s.%s", TeamID, ServiceID)

	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %v", err)
	}

	return signedToken, nil
}

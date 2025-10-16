package main

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/andybalholm/brotli"
	_ "github.com/lib/pq"
)

var (
	DIGITALOCEAN_AGENT_ENDPOINT = "https://ut6ob55zljky5afju6quqk3l.agents.do-ai.run"
	DIGITALOCEAN_ACCESS_KEY     = "R7Upb3NzoirY_D_hfy1DZlE0f_QBoNgC"
)

const (
	APIBaseURL         = "https://1rpapp.in/v1"
	LocalWeatherAPIURL = "http://localhost:8080/weather"
	GeocodingURL       = "https://api.maptiler.com/geocoding"
	MapTilerKey        = "JMd4Lw3d7t9KOrgDEt9k"
	MaxRecommendations = 10
)

var headingStyles = []string{
	"time-based", "weather-focused", "product-centric", "emotion-driven",
	"action-oriented", "benefit-focused", "curiosity-sparking", "urgency-based",
}

type ProductTiming struct {
	Active      bool   `json:"active"`
	DailyActive bool   `json:"daily_active"`
	DailyStart  string `json:"daily_start"`
	DailyEnd    string `json:"daily_end"`
}

type Product struct {
	ID           interface{}     `json:"id"`
	Name         string          `json:"name"`
	Category     string          `json:"category"`
	Price        float64         `json:"price"`
	SellingPrice interface{}     `json:"selling_price"`
	FinalPrice   interface{}     `json:"final_price"`
	Active       bool            `json:"active"`
	SaleCount    int             `json:"sale_count"`
	Timings      []ProductTiming `json:"timings"`
}

type CategoryData struct {
	CategoryName string    `json:"category_name"`
	Name         string    `json:"name"`
	Products     []Product `json:"products"`
}

type APIResponse struct {
	Data []CategoryData `json:"data"`
}

type NotificationSlot struct {
	SlotNumber   int                      `json:"slot_number"`
	StartTime    string                   `json:"start_time"`
	EndTime      string                   `json:"end_time"`
	Heading      string                   `json:"heading"`
	Notification string                   `json:"notification"`
	Products     []map[string]interface{} `json:"products"`
	HeadingStyle string                   `json:"heading_style"`
	SlotName     string                   `json:"slot_name"`
}

type NotificationResult struct {
	WorkingHours string                 `json:"working_hours"`
	Frequency    int                    `json:"frequency"`
	Slots        []NotificationSlot     `json:"slots"`
	Weather      map[string]interface{} `json:"weather"`
	Location     string                 `json:"location"`
	District     string                 `json:"district"`
	State        string                 `json:"state"`
	Country      string                 `json:"country"`
	Festivals    []string               `json:"festivals"`
	Timestamp    string                 `json:"timestamp"`
}

type RequestData struct {
	Latitude      float64  `json:"latitude"`
	Longitude     float64  `json:"longitude"`
	TenantID      string   `json:"tenant_id"`
	Frequency     int      `json:"frequency"`
	SelectedSlots []string `json:"selected_slots"`
}

type GeocodingResponse struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
	Query    []float64 `json:"query"`
}

type Feature struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	PlaceName string    `json:"place_name"`
	PlaceType []string  `json:"place_type"`
	Context   []Context `json:"context"`
}

type Context struct {
	ID               string `json:"id"`
	Text             string `json:"text"`
	PlaceDesignation string `json:"place_designation"`
	Kind             string `json:"kind"`
}

type LocationInfo struct {
	District string
	State    string
	Country  string
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Slot-Based Notification Generator</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            max-width: 700px;
            width: 100%;
            padding: 40px;
        }
        h1 {
            color: #667eea;
            text-align: center;
            margin-bottom: 30px;
            font-size: 28px;
        }
        .input-group {
            margin-bottom: 20px;
        }
        label {
            display: block;
            color: #555;
            font-weight: 600;
            margin-bottom: 8px;
        }
        input, select {
            width: 100%;
            padding: 12px;
            border: 2px solid #e0e0e0;
            border-radius: 8px;
            font-size: 16px;
            transition: border-color 0.3s;
            background-color: white;
        }
        input:focus, select:focus {
            outline: none;
            border-color: #667eea;
        }
        .checkbox-group {
            display: grid;
            grid-template-columns: 1fr;
            gap: 12px;
            margin-top: 10px;
        }
        .checkbox-item {
            display: flex;
            align-items: center;
            padding: 12px;
            border: 2px solid #e0e0e0;
            border-radius: 8px;
            cursor: pointer;
            transition: all 0.3s;
        }
        .checkbox-item:hover {
            border-color: #667eea;
            background: #f8f9ff;
        }
        .checkbox-item input[type="checkbox"] {
            width: 20px;
            height: 20px;
            margin-right: 12px;
            cursor: pointer;
        }
        .checkbox-item.checked {
            border-color: #667eea;
            background: #f0f3ff;
        }
        .slot-label {
            font-weight: 500;
            color: #333;
            flex: 1;
        }
        .slot-time {
            color: #888;
            font-size: 14px;
        }
        button {
            width: 100%;
            padding: 14px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            border-radius: 8px;
            font-size: 16px;
            font-weight: 600;
            cursor: pointer;
            transition: transform 0.2s;
        }
        button:hover { transform: translateY(-2px); }
        button:active { transform: translateY(0); }
        button:disabled {
            background: #ccc;
            cursor: not-allowed;
            transform: none;
        }
        .status {
            margin-top: 20px;
            padding: 12px;
            border-radius: 8px;
            text-align: center;
            font-weight: 500;
            display: none;
        }
        .status.info { background: #e3f2fd; color: #1976d2; display: block; }
        .status.success { background: #e8f5e9; color: #388e3c; display: block; }
        .status.error { background: #ffebee; color: #d32f2f; display: block; }
        .result {
            margin-top: 30px;
            display: none;
            max-height: 600px;
            overflow-y: auto;
        }
        .result.show { display: block; }
        .slot-container {
            background: #f5f5f5;
            border-radius: 8px;
            padding: 20px;
            margin: 15px 0;
            border-left: 5px solid #667eea;
        }
        .slot-header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 12px;
            border-radius: 6px;
            margin-bottom: 12px;
            font-weight: 600;
        }
        .slot-style {
            color: #888;
            font-size: 12px;
            background: #e8e8e8;
            padding: 4px 8px;
            border-radius: 4px;
            display: inline-block;
            margin-bottom: 10px;
        }
        .notification-box {
            background: white;
            padding: 12px;
            border-radius: 6px;
            margin: 8px 0;
        }
        .notification-heading {
            font-size: 16px;
            font-weight: 600;
            color: #333;
            margin-bottom: 6px;
        }
        .notification-text {
            color: #666;
            font-size: 14px;
            line-height: 1.4;
        }
        .location-btn {
            background: linear-gradient(135deg, #11998e 0%, #38ef7d 100%);
            margin-bottom: 15px;
        }
        .info-text {
            color: #666;
            font-size: 14px;
            margin: 10px 0;
        }
        .summary-section {
            background: #f0f7ff;
            padding: 15px;
            border-radius: 8px;
            margin-bottom: 20px;
            border-left: 4px solid #667eea;
        }
        .summary-title {
            font-weight: 600;
            color: #667eea;
            margin-bottom: 8px;
        }
        .products-list {
            background: white;
            padding: 12px;
            border-radius: 6px;
            margin-top: 10px;
            max-height: 200px;
            overflow-y: auto;
        }
        .product-item {
            padding: 8px;
            border-bottom: 1px solid #eee;
            font-size: 13px;
            color: #555;
        }
        .product-item:last-child {
            border-bottom: none;
        }
        .slot-badge {
            display: inline-block;
            padding: 4px 8px;
            background: #667eea;
            color: white;
            border-radius: 4px;
            font-size: 12px;
            margin-left: 8px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🔔 Notification Generator</h1>
        
        <button class="location-btn" onclick="getLocation()">📍 Get My Location</button>
        
        <div class="input-group">
            <label for="latitude">Latitude</label>
            <input type="number" step="any" id="latitude" placeholder="17.6868" required>
        </div>
        
        <div class="input-group">
            <label for="longitude">Longitude</label>
            <input type="number" step="any" id="longitude" placeholder="83.2185" required>
        </div>
        
        <div class="input-group">
            <label for="tenantId">Tenant ID</label>
            <input type="text" id="tenantId" placeholder="Enter your tenant ID" required>
        </div>

        <div class="input-group">
            <label>Select Time Slots</label>
            <div class="checkbox-group">
                <label class="checkbox-item" onclick="toggleCheckbox(this)">
                    <input type="checkbox" value="morning" data-start="08:00" data-end="12:00">
                    <span class="slot-label">🌅 Morning <span class="slot-time">(8:00 AM - 12:00 PM)</span></span>
                </label>
                <label class="checkbox-item" onclick="toggleCheckbox(this)">
                    <input type="checkbox" value="afternoon" data-start="12:00" data-end="17:00">
                    <span class="slot-label">☀️ Afternoon <span class="slot-time">(12:00 PM - 5:00 PM)</span></span>
                </label>
                <label class="checkbox-item" onclick="toggleCheckbox(this)">
                    <input type="checkbox" value="evening" data-start="17:00" data-end="21:00">
                    <span class="slot-label">🌆 Evening <span class="slot-time">(5:00 PM - 9:00 PM)</span></span>
                </label>

            </div>
        </div>

        <div class="input-group">
            <label for="frequency">Total Number of Notifications</label>
            <input type="number" id="frequency" placeholder="8" min="1" max="50" value="8" required>
            <small style="color: #888; margin-top: 5px; display: block;">Notifications will be distributed equally across selected slots</small>
        </div>
        
        <button onclick="generateNotifications()" id="generateBtn">✨ Generate Notifications</button>
        
        <div class="status" id="status"></div>
        
        <div class="result" id="result">
            <div class="summary-section">
                <div class="summary-title">📊 Summary</div>
                <p class="info-text"><strong>Total Notifications:</strong> <span id="summaryFreq"></span></p>
                <p class="info-text"><strong>Selected Slots:</strong> <span id="summarySlots"></span></p>
                <p class="info-text"><strong>Location:</strong> <span id="summaryLocation"></span></p>
                <p class="info-text"><strong>District:</strong> <span id="summaryDistrict"></span></p>
                <p class="info-text"><strong>State:</strong> <span id="summaryState"></span></p>
                <p class="info-text"><strong>Festivals:</strong> <span id="summaryFestivals"></span></p>
            </div>
            <div id="slotsContainer"></div>
        </div>
    </div>

    <script>
        function toggleCheckbox(label) {
            const checkbox = label.querySelector('input[type="checkbox"]');
            setTimeout(() => {
                if (checkbox.checked) {
                    label.classList.add('checked');
                } else {
                    label.classList.remove('checked');
                }
            }, 10);
        }

        function getLocation() {
            showStatus('Getting your location...', 'info');
            if (navigator.geolocation) {
                navigator.geolocation.getCurrentPosition(
                    function(position) {
                        document.getElementById('latitude').value = position.coords.latitude.toFixed(4);
                        document.getElementById('longitude').value = position.coords.longitude.toFixed(4);
                        showStatus('Location detected successfully!', 'success');
                    },
                    function(error) {
                        showStatus('Unable to get location. Please enter manually.', 'error');
                    }
                );
            } else {
                showStatus('Geolocation is not supported by your browser.', 'error');
            }
        }

        async function generateNotifications() {
            const lat = parseFloat(document.getElementById('latitude').value);
            const lon = parseFloat(document.getElementById('longitude').value);
            const tenantId = document.getElementById('tenantId').value.trim();
            const frequency = parseInt(document.getElementById('frequency').value);

            const checkboxes = document.querySelectorAll('.checkbox-item input[type="checkbox"]:checked');
            const selectedSlots = Array.from(checkboxes).map(cb => cb.value);

            if (!lat || !lon || !tenantId || !frequency) {
                showStatus('Please fill all fields', 'error');
                return;
            }

            if (selectedSlots.length === 0) {
                showStatus('Please select at least one time slot', 'error');
                return;
            }

            const btn = document.getElementById('generateBtn');
            btn.disabled = true;
            btn.textContent = 'Generating...';
            showStatus('Processing your request...', 'info');
            document.getElementById('result').classList.remove('show');

            try {
                const response = await fetch('/generate', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        latitude: lat,
                        longitude: lon,
                        tenant_id: tenantId,
                        frequency: frequency,
                        selected_slots: selectedSlots
                    })
                });

                const data = await response.json();

                if (response.ok) {
                    document.getElementById('summaryFreq').textContent = data.frequency;
                    document.getElementById('summarySlots').textContent = selectedSlots.map(s => 
                        s.charAt(0).toUpperCase() + s.slice(1)).join(', ');
                    document.getElementById('summaryLocation').textContent = data.location;
                    document.getElementById('summaryDistrict').textContent = data.district || 'N/A';
                    document.getElementById('summaryState').textContent = data.state || 'N/A';
                    document.getElementById('summaryFestivals').textContent = 
                        data.festivals && data.festivals.length > 0 ? data.festivals.join(', ') : 'None today';

                    const slotsContainer = document.getElementById('slotsContainer');
                    slotsContainer.innerHTML = '';

                    data.slots.forEach(function(slot) {
                        const slotDiv = document.createElement('div');
                        slotDiv.className = 'slot-container';
                        
                        let productsHtml = '<div class="products-list">';
                        if (slot.products && slot.products.length > 0) {
                            slot.products.forEach(function(product, index) {
                                productsHtml += '<div class="product-item">' + (index + 1) + '. ' + 
                                    product.name + ' - ₹' + product.price.toFixed(2) + ' (' + product.category + ')</div>';
                            });
                        }
                        productsHtml += '</div>';
                        
                        slotDiv.innerHTML = 
                            '<div class="slot-header">Notification ' + slot.slot_number + 
                            '<span class="slot-badge">' + slot.slot_name + '</span>' +
                            '<br><small>' + slot.start_time + ' to ' + slot.end_time + '</small></div>' +
                            '<span class="slot-style">Style: ' + slot.heading_style + '</span>' +
                            '<div class="notification-box">' +
                            '<div class="notification-heading">' + slot.heading + '</div>' +
                            '<div class="notification-text">' + slot.notification + '</div>' +
                            '</div>' +
                            '<div style="margin-top: 12px;"><strong style="color: #667eea;">Available Products:</strong>' +
                            productsHtml + '</div>';
                        slotsContainer.appendChild(slotDiv);
                    });

                    document.getElementById('result').classList.add('show');
                    showStatus('Generated ' + data.slots.length + ' notifications successfully!', 'success');
                } else {
                    showStatus(data.error || 'Failed to generate notifications', 'error');
                }
            } catch (error) {
                showStatus('Network error: ' + error.message, 'error');
            } finally {
                btn.disabled = false;
                btn.textContent = '✨ Generate Notifications';
            }
        }

        function showStatus(message, type) {
            const status = document.getElementById('status');
            status.textContent = message;
            status.className = 'status ' + type;
        }
    </script>
</body>
</html>
`

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getHeadingStyle(slotNumber int) string {
	rand.Seed(time.Now().UnixNano() + int64(slotNumber))
	return headingStyles[rand.Intn(len(headingStyles))]
}

func getProductID(id interface{}) string {
	switch v := id.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%.0f", v)
	case int:
		return fmt.Sprintf("%d", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func getPrice(p Product) float64 {
	if sp, ok := p.SellingPrice.(float64); ok && sp > 0 {
		return sp
	}
	if fp, ok := p.FinalPrice.(float64); ok && fp > 0 {
		return fp
	}
	return p.Price
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func formatTime12Hour(t time.Time) string {
	hour := t.Hour()
	minute := t.Minute()
	period := "AM"

	if hour >= 12 {
		period = "PM"
		if hour > 12 {
			hour -= 12
		}
	}
	if hour == 0 {
		hour = 12
	}

	return fmt.Sprintf("%d:%02d %s", hour, minute, period)
}

func getSlotTimes(slotName string) (string, string, string) {
	slotMap := map[string][]string{
		"morning":   {"08:00", "12:00", "🌅 Morning"},
		"afternoon": {"12:00", "17:00", "☀️ Afternoon"},
		"evening":   {"17:00", "21:00", "🌆 Evening"},
		"night":     {"21:00", "23:59", "🌙 Night"},
	}
	if times, exists := slotMap[slotName]; exists {
		return times[0], times[1], times[2]
	}
	return "08:00", "12:00", "Unknown"
}

func calculateSlotsFromSelection(selectedSlots []string, totalFrequency int) []map[string]interface{} {
	numSlots := len(selectedSlots)
	if numSlots == 0 {
		return []map[string]interface{}{}
	}

	notificationsPerSlot := totalFrequency / numSlots
	remainder := totalFrequency % numSlots

	allSlots := make([]map[string]interface{}, 0)
	globalSlotNumber := 1

	for slotIndex, slotName := range selectedSlots {
		startTime, endTime, displayName := getSlotTimes(slotName)

		notifCount := notificationsPerSlot
		if slotIndex < remainder {
			notifCount++
		}

		start, _ := time.Parse("15:04", startTime)
		end, _ := time.Parse("15:04", endTime)

		if end.Before(start) {
			end = end.Add(24 * time.Hour)
		}

		totalDuration := end.Sub(start)
		subSlotDuration := totalDuration / time.Duration(notifCount)

		for i := 0; i < notifCount; i++ {
			subSlotStart := start.Add(time.Duration(i) * subSlotDuration)
			subSlotEnd := start.Add(time.Duration(i+1) * subSlotDuration)

			startStr := formatTime12Hour(subSlotStart)
			endStr := formatTime12Hour(subSlotEnd)

			allSlots = append(allSlots, map[string]interface{}{
				"slot_number": globalSlotNumber,
				"start":       subSlotStart.Format("15:04"),
				"end":         subSlotEnd.Format("15:04"),
				"start_12hr":  startStr,
				"end_12hr":    endStr,
				"slot_name":   displayName,
				"parent_slot": slotName,
			})
			globalSlotNumber++
		}
	}

	return allSlots
}

func fetchWeather(lat, lon float64) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s?lat=%.4f&lon=%.4f", LocalWeatherAPIURL, lat, lon)
	log.Printf("Fetching weather from: %s", url)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Weather API connection error: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Weather API returned status: %d", resp.StatusCode)
		return nil, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading weather response: %v", err)
		return nil, err
	}

	var weatherResp map[string]interface{}
	if err := json.Unmarshal(body, &weatherResp); err != nil {
		log.Printf("Error parsing weather JSON: %v", err)
		return nil, err
	}

	log.Printf("Weather data parsed successfully")
	return weatherResp, nil
}

func fetchLocation(lat, lon float64) (*LocationInfo, error) {
	url := fmt.Sprintf("%s/%.4f,%.4f.json?key=%s", GeocodingURL, lon, lat, MapTilerKey)
	log.Printf("Fetching location from: %s", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept-Encoding", "gzip, deflate, br")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Location API error: %v", err)
		return nil, fmt.Errorf("failed to fetch location: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("Location API Response Status: %d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var body []byte
	contentEncoding := resp.Header.Get("Content-Encoding")

	if contentEncoding == "br" {
		reader := brotli.NewReader(resp.Body)
		body, err = io.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress Brotli: %w", err)
		}
	} else if contentEncoding == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzReader.Close()
		body, err = io.ReadAll(gzReader)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress gzip: %w", err)
		}
	} else {
		fullBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		if len(fullBody) >= 2 && fullBody[0] == 0x1f && fullBody[1] == 0x8b {
			gzReader, err := gzip.NewReader(bytes.NewReader(fullBody))
			if err != nil {
				return nil, fmt.Errorf("failed to create gzip reader: %w", err)
			}
			defer gzReader.Close()
			body, err = io.ReadAll(gzReader)
			if err != nil {
				return nil, fmt.Errorf("failed to decompress: %w", err)
			}
		} else {
			body = fullBody
		}
	}

	var geoResponse GeocodingResponse
	if err := json.Unmarshal(body, &geoResponse); err != nil {
		log.Printf("JSON decode error: %v", err)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	locInfo := &LocationInfo{}

	for _, feature := range geoResponse.Features {
		if len(feature.PlaceType) > 0 {
			placeType := feature.PlaceType[0]
			if placeType == "county" && locInfo.District == "" {
				locInfo.District = feature.Text
			}
			if placeType == "region" && locInfo.State == "" {
				locInfo.State = feature.Text
			}
			if placeType == "country" && locInfo.Country == "" {
				locInfo.Country = feature.Text
			}
		}

		for _, ctx := range feature.Context {
			if ctx.PlaceDesignation == "state" && locInfo.State == "" {
				locInfo.State = ctx.Text
			}
			if ctx.Kind == "admin_area" && ctx.PlaceDesignation != "state" && locInfo.District == "" {
				locInfo.District = ctx.Text
			}
		}
	}

	log.Printf("Extracted - District: %s, State: %s, Country: %s", locInfo.District, locInfo.State, locInfo.Country)
	return locInfo, nil
}

func getFestivals(date, state string) []string {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "15.206.128.228"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "psql"),
		getEnv("DB_NAME", "postgres"))

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return []string{}
	}
	defer db.Close()

	query := `SELECT DISTINCT holidayname FROM festival 
		WHERE holidaydate = $1 AND (LOWER(TRIM(state_name)) = LOWER(TRIM($2)) OR LOWER(TRIM(state_name)) = 'all india')
		ORDER BY holidayname`

	rows, err := db.Query(query, date, state)
	if err != nil {
		return []string{}
	}
	defer rows.Close()

	var results []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			results = append(results, name)
		}
	}
	return results
}

func parseTiming(product Product, currentTime time.Time) (bool, string) {
	for _, t := range product.Timings {
		if !t.Active || !t.DailyActive {
			continue
		}
		start, err1 := time.Parse("03:04 PM", strings.TrimSpace(t.DailyStart))
		end, err2 := time.Parse("03:04 PM", strings.TrimSpace(t.DailyEnd))
		if err1 != nil || err2 != nil {
			continue
		}

		startTime := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(),
			start.Hour(), start.Minute(), 0, 0, currentTime.Location())
		endTime := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(),
			end.Hour(), end.Minute(), 0, 0, currentTime.Location())

		inRange := false
		if startTime.Before(endTime) || startTime.Equal(endTime) {
			inRange = !currentTime.Before(startTime) && !currentTime.After(endTime)
		} else {
			inRange = !currentTime.Before(startTime) || !currentTime.After(endTime)
		}

		if inRange {
			return true, fmt.Sprintf("%s - %s", t.DailyStart, t.DailyEnd)
		}
	}
	return false, ""
}

func parseSlotTime(slotTimeStr string) time.Time {
	t, _ := time.Parse("15:04", slotTimeStr)
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location())
}

func fetchProductsForSlot(tenantID string, slotTime string) ([]map[string]interface{}, error) {
	url := fmt.Sprintf("%s/fetch-all-products?tenant_id=%s", APIBaseURL, tenantID)
	log.Printf("Fetching products from: %s for slot time: %s", url, slotTime)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Product API connection error: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Product API returned status: %d", resp.StatusCode)
		return nil, fmt.Errorf("product API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading product response: %v", err)
		return nil, err
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		log.Printf("Error parsing product JSON: %v", err)
		return nil, err
	}

	slotDateTime := parseSlotTime(slotTime)
	var availableProducts []map[string]interface{}
	totalProducts := 0

	for _, category := range apiResp.Data {
		categoryName := category.CategoryName
		if categoryName == "" {
			categoryName = category.Name
		}

		for _, product := range category.Products {
			totalProducts++

			if !product.Active {
				continue
			}

			available, window := parseTiming(product, slotDateTime)
			if available {
				productMap := map[string]interface{}{
					"id":            getProductID(product.ID),
					"name":          product.Name,
					"category":      categoryName,
					"price":         getPrice(product),
					"sale_count":    product.SaleCount,
					"timing_window": window,
				}
				availableProducts = append(availableProducts, productMap)
			}
		}
	}

	log.Printf("Slot %s: Total products: %d, Available now: %d", slotTime, totalProducts, len(availableProducts))

	if len(availableProducts) == 0 {
		return nil, fmt.Errorf("no products available for slot %s (checked %d products)", slotTime, totalProducts)
	}

	rand.Shuffle(len(availableProducts), func(i, j int) {
		availableProducts[i], availableProducts[j] = availableProducts[j], availableProducts[i]
	})

	numToSelect := MaxRecommendations
	if len(availableProducts) < numToSelect {
		numToSelect = len(availableProducts)
	}

	log.Printf("Selected %d products for slot %s", numToSelect, slotTime)
	return availableProducts[:numToSelect], nil
}

func generateAINotification(slotNumber int, weather map[string]interface{}, location, state, district string,
	festivals []string, products []map[string]interface{}, slotTime, slotName string) (string, string, error) {

	contextData := map[string]interface{}{
		"time":      slotTime,
		"slot_name": slotName,
		"location":  location,
		"district":  district,
		"state":     state,
		"weather":   weather,
		"festivals": festivals,
		"products":  products,
	}

	contextJSON, _ := json.MarshalIndent(contextData, "", "  ")

	headingStyle := getHeadingStyle(slotNumber)
	prompt := fmt.Sprintf(`You are a creative notification generator for a restaurant/food platform.

Current Context:
Time: %s
Slot: %s
Location: %s
District: %s
State: %s
Slot Number: %d
Full Context: %s

Task: Create ONE engaging notification for this specific time slot.

PRODUCT SELECTION:
- Pick ONE product from the list that best matches current weather and time
- Hot weather (>30 degrees C): Light items, soups, refreshing dishes
- Cold/Rainy: Hot comfort foods, biryanis
- Moderate: Any product

HEADING (max 50 chars) - Style: %s:
- time-based: Focus on time of day
- weather-focused: Highlight weather
- product-centric: Lead with dish
- emotion-driven: Tap into feelings
- action-oriented: Use strong verbs
- benefit-focused: Highlight benefits
- curiosity-sparking: Create intrigue
- urgency-based: Create FOMO
- Include 1-2 emojis
- If festival exists, integrate it

NOTIFICATION (120-160 chars):
- Weather-aware context
- Introduce the selected product
- Include 2-3 emojis
- Clear call-to-action
- Match the time context

Return ONLY valid JSON:
{
  "heading": "Your heading with emojis",
  "notification": "Your message with emojis"
}`, slotTime, slotName, location, district, state, slotNumber, string(contextJSON), headingStyle)

	payload := map[string]interface{}{
		"model": "llm",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	payloadBytes, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/chat/completions", DIGITALOCEAN_AGENT_ENDPOINT),
		bytes.NewBuffer(payloadBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", DIGITALOCEAN_ACCESS_KEY))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var apiResponse struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return "", "", err
	}

	if len(apiResponse.Choices) == 0 {
		return "", "", fmt.Errorf("no response from AI")
	}

	content := strings.TrimSpace(apiResponse.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var notification struct {
		Heading      string `json:"heading"`
		Notification string `json:"notification"`
	}

	if err := json.Unmarshal([]byte(content), &notification); err != nil {
		return "", "", err
	}

	return notification.Heading, notification.Notification, nil
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.New("home").Parse(htmlTemplate)
	tmpl.Execute(w, nil)
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RequestData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request data"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	log.Printf("Processing request for Lat: %.4f, Lon: %.4f, Tenant: %s", req.Latitude, req.Longitude, req.TenantID)
	log.Printf("Total Frequency: %d, Selected Slots: %v", req.Frequency, req.SelectedSlots)

	if len(req.SelectedSlots) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "No time slots selected"})
		return
	}

	slots := calculateSlotsFromSelection(req.SelectedSlots, req.Frequency)
	if len(slots) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to calculate slots"})
		return
	}

	log.Printf("Generated %d notification slots", len(slots))

	currentTime := time.Now()
	date := currentTime.Format("2006-01-02")

	weather, err := fetchWeather(req.Latitude, req.Longitude)
	if err != nil {
		log.Printf("Weather fetch error: %v", err)
		weather = map[string]interface{}{
			"currentWeather": map[string]interface{}{
				"temperature":   25.0,
				"humidity":      60.0,
				"conditionCode": "PartlyCloudy",
			},
		}
	}

	locInfo, err := fetchLocation(req.Latitude, req.Longitude)
	if err != nil {
		log.Printf("Location fetch error: %v", err)
		locInfo = &LocationInfo{
			District: "Unknown",
			State:    "Unknown",
			Country:  "Unknown",
		}
	}

	location := fmt.Sprintf("%s, %s, %s", locInfo.District, locInfo.State, locInfo.Country)
	log.Printf("Location resolved: %s", location)

	festivals := getFestivals(date, locInfo.State)
	log.Printf("Found %d festivals for %s in %s", len(festivals), date, locInfo.State)

	notificationSlots := make([]NotificationSlot, 0)

	for _, slot := range slots {
		slotNum := slot["slot_number"].(int)
		slotStart := slot["start"].(string)
		slotName := slot["slot_name"].(string)

		log.Printf("Generating notification for Slot %d (%s): %s - %s",
			slotNum, slotName, slot["start_12hr"].(string), slot["end_12hr"].(string))

		products, err := fetchProductsForSlot(req.TenantID, slotStart)
		if err != nil {
			log.Printf("Product fetch error for slot %d: %v", slotNum, err)
			continue
		}

		log.Printf("Found %d products for slot %d", len(products), slotNum)

		heading, notification, err := generateAINotification(
			slotNum,
			weather,
			location,
			locInfo.State,
			locInfo.District,
			festivals,
			products,
			slot["start_12hr"].(string),
			slotName,
		)

		if err != nil {
			log.Printf("AI generation error for slot %d: %v", slotNum, err)
			continue
		}

		notifSlot := NotificationSlot{
			SlotNumber:   slotNum,
			StartTime:    slot["start_12hr"].(string),
			EndTime:      slot["end_12hr"].(string),
			Heading:      heading,
			Notification: notification,
			Products:     products,
			HeadingStyle: getHeadingStyle(slotNum),
			SlotName:     slotName,
		}

		notificationSlots = append(notificationSlots, notifSlot)
	}

	if len(notificationSlots) == 0 {
		log.Printf("Failed to generate any notifications")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to generate notifications"})
		return
	}

	result := NotificationResult{
		WorkingHours: fmt.Sprintf("%d notifications across %d slots", req.Frequency, len(req.SelectedSlots)),
		Frequency:    req.Frequency,
		Slots:        notificationSlots,
		Weather:      weather,
		Location:     location,
		District:     locInfo.District,
		State:        locInfo.State,
		Country:      locInfo.Country,
		Festivals:    festivals,
		Timestamp:    currentTime.Format(time.RFC3339),
	}

	log.Printf("Successfully generated %d notifications", len(notificationSlots))
	json.NewEncoder(w).Encode(result)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/generate", generateHandler)

	port := getEnv("PORT", "8081")
	log.Printf("🚀 Server starting on http://localhost:%s", port)
	log.Printf("📍 Location service: MapTiler Geocoding API")
	log.Printf("🌤️  Weather service: Local API at %s", LocalWeatherAPIURL)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

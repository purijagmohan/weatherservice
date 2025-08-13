package handler

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
    "time"
   
    "github.com/purijagmohan/weatherservice/model"
    "github.com/purijagmohan/weatherservice/utils"
)
// Single handler for all Get, Post, Put, Delete for /api/weather. Implemented Get only for this case
func WeatherHandler(response http.ResponseWriter, request *http.Request) {
    
    switch request.Method {
    case http.MethodGet:
        getWeather(response, request)
    case http.MethodPost: // Just added a placeholder for Post method. Redundant for now.
        fmt.Println("Placeholder for Post Method. Similar for Put and Delete")
    default:
        writeError(response, http.StatusMethodNotAllowed, "Method not allowed", "Invalid request")
    }
}

func getWeather(response http.ResponseWriter, request *http.Request) {
    
    latStr := request.URL.Query().Get("lat")
    lonStr := request.URL.Query().Get("lon")

    if latStr == "" || lonStr == "" {
        writeError(response, http.StatusBadRequest, "Missing query parameters", "lat and lon are required")
        return
    }

    lat, err1 := strconv.ParseFloat(latStr, 64)
    lon, err2 := strconv.ParseFloat(lonStr, 64)
    if err1 != nil || err2 != nil {
        writeError(response, http.StatusBadRequest, "Invalid coordinates", "lat and lon must be valid numbers")
        return
    }

    // Step 1: fetch the correct grid forecast API for a point location, 
    // https://api.weather.gov/points/{latitude},{longitude}
    client := utils.NewHTTPClient()
    resp, err := utils.GetWithRetry(client, fmt.Sprintf("https://api.weather.gov/points/%f,%f", lat, lon), 3, 1*time.Second)
    if err != nil {
        writeError(response, http.StatusInternalServerError, "Failed to fetch nws point api", err.Error())
        return
    }
    defer resp.Body.Close()

    var nwsPointResponse model.NwsPointsResponse
    if err := json.NewDecoder(resp.Body).Decode(&nwsPointResponse); err != nil {
        writeError(response, http.StatusInternalServerError, "Error parsing nws point api response", err.Error())
        return
    }

    // Step 2: Use grid forecast API to obtain forcast for the day, 
    // first element in the forecast api contains todays data
    resp2, err2 := utils.GetWithRetry(client, nwsPointResponse.Properties.Forecast, 3, 1*time.Second)
    if err2 != nil {
        writeError(response, http.StatusInternalServerError, "Failed to fetch forecast api", err2.Error())
        return
    }
    defer resp2.Body.Close()

    var nwsForecast model.NwsForecast
    if err := json.NewDecoder(resp2.Body).Decode(&nwsForecast); err != nil {
        writeError(response, http.StatusInternalServerError, "Error parsing forecast api response", err.Error())
        return
    }

    // Step 3:. Read the first element that conatins today's forcast
    if len(nwsForecast.Properties.Periods) == 0 {
        writeError(response, http.StatusInternalServerError, "No forecast data", "The forecast API returned no periods")
        return
    }
    today := nwsForecast.Properties.Periods[0]

    // Step 4. Build final response
    responseJSON := map[string]interface{}{
    "validPeriod":   today.Name,
    "shortForecast": today.ShortForecast,
    "temperature":   today.Temperature,
    "remarks": characterizeTemp(today.Temperature),
    }
    

    // Step 5: Send JSON response
    response.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(response).Encode(responseJSON); err != nil {
        writeError(response, http.StatusInternalServerError, "Error sending response", err.Error())
    }
}

func writeError(response http.ResponseWriter, status int, msg string, details string) {
    response.Header().Set("Content-Type", "application/json")
    response.WriteHeader(status)
    json.NewEncoder(response).Encode(model.ErrorResponse{
        Error:   msg,
        Details: details,
    })
}

func characterizeTemp(t int) string {
    if t >= 90 {
        return "hot"
    } else if t <= 40 {
        return "cold"
    } else {
        return "moderate"
    }
}



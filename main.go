package main

import (
    "log"
    "net/http"
    "github.com/purijagmohan/weatherservice/handler"
)

func main() {

    // Create a mux to handle traffic
    mux := http.NewServeMux() 
    // Each request will be handled in separate gorotuine 
    mux.HandleFunc("/api/weather", handler.WeatherHandler) 
    
    // Start the server to serve at port 8080
    httpserver := &http.Server{
        Addr:    ":8080", 
        Handler: mux,
    }
    if err := httpserver.ListenAndServe(); err != nil {
        log.Fatal(err)
    }

}

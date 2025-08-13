package utils

import (
    "errors"
    "net/http"
    "time"
)

func NewHTTPClient() *http.Client {
    return &http.Client{
        Timeout: 10 * time.Second,
    }
}

// All external calls must be retried as a stability pattern
func GetWithRetry(client *http.Client, url string, maxRetries int, delay time.Duration) (*http.Response, error) {
    var resp *http.Response
    var err error

    for attempt := 0; attempt < maxRetries; attempt++ {
        resp, err = client.Get(url)
        if err == nil && resp.StatusCode < 500 { // retry only on network errors or 5xx
            return resp, nil
        }

        if resp != nil {
            resp.Body.Close() // avoid leaking connections
        }

        time.Sleep(delay)
    }

    return nil, errors.New("failed after retries: " + err.Error())
}

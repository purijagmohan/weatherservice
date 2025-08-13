package model

type NwsPointsResponse struct {
  Properties struct {
    Forecast string `json:"forecast"`
  } `json:"properties"`
}

type NwsForecast struct {
  Properties struct {
    Periods []struct {
      Name         string  `json:"name"`
      ShortForecast string  `json:"shortForecast"`
      Temperature  int     `json:"temperature"`
    } `json:"periods"`
  } `json:"properties"`
}

type ErrorResponse struct {
    Error   string `json:"error"`
    Details string `json:"details,omitempty"`
}

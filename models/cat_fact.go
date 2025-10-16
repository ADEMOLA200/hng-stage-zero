package models

// CatFactResponse represents the response from Cat Facts API
type CatFactResponse struct {
    Fact   string `json:"fact"`
    Length int    `json:"length"`
}

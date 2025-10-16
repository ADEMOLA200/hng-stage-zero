package models

// ProfileResponse represents the main response structure
type ProfileResponse struct {
    Status    string    `json:"status"`
    User      User      `json:"user"`
    Timestamp string    `json:"timestamp"`
    Fact      string    `json:"fact"`
}

package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ADEMOLA200/hng-stage-zero/models"
)

type CatFactService struct {
    client *http.Client
}

func NewCatFactService() *CatFactService {
    return &CatFactService{
        client: &http.Client{
            Timeout: 5 * time.Second, // 5 seconds timeout
        },
    }
}

func (s *CatFactService) GetRandomFact() (string, error) {
    resp, err := s.client.Get("https://catfact.ninja/fact")
    if err != nil {
        return "", fmt.Errorf("failed to fetch cat fact: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("cat facts API returned status: %d", resp.StatusCode)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", fmt.Errorf("failed to read response: %w", err)
    }

    var factResp models.CatFactResponse
    if err := json.Unmarshal(body, &factResp); err != nil {
        return "", fmt.Errorf("failed to parse cat fact response: %w", err)
    }

    return factResp.Fact, nil
}

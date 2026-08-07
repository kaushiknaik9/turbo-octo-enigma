package health

import (
	"net/http"
	"time"

	"github.com/kaushiknaik9/turbo-octo-enigma/internal/backend"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/response"
)

type HealthCheck struct {
	backends []*backend.Backend
}

func NewHealthCheck(backends []*backend.Backend) *HealthCheck {
	return &HealthCheck{
		backends: backends,
	}
}

func (hc *HealthCheck) CheckBackend(b *backend.Backend) {
	url := b.URL
	url_health := url.String() + "/health"
	req, err := http.NewRequest("GET", url_health, nil)
	response.Error_msg(err, "Cannot send request to backends")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		b.SetAlive(false)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		b.SetAlive(true)
	} else {
		b.SetAlive(false)
	}
}

func (hc *HealthCheck) CheckBackends() {
	for _, backend := range hc.backends {
		hc.CheckBackend(backend)
	}
}

func (hc *HealthCheck) Start() {
	for {
		hc.CheckBackends()
		time.Sleep(15 * time.Second)
	}
}

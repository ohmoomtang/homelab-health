package checker

import (
	"fmt"
	"net/http"
	"time"

	"oot.me/homelab-health/internal/config"
)

type CheckedResult struct {
	Service config.Service
	Status  string
	Latency time.Duration
}

func CheckServices(services []config.Service) (results []CheckedResult, err error) {
	client := http.Client{Timeout: 5 * time.Second}
	ch := make(chan CheckedResult, len(services))
	for _, service := range services {
		go func(svc config.Service) {
			result := CheckedResult{
				Service: svc,
				// other fields filled in as you go
			}
			start := time.Now()
			resp, localErr := client.Get(svc.Url)
			latency := time.Since(start)
			if localErr != nil {
				result.Status = "timeout"
				result.Latency = latency
			}
			if resp != nil {
				result.Status = fmt.Sprintf("%d", resp.StatusCode)
				result.Latency = latency
				resp.Body.Close()
			}
			ch <- result
		}(service)
	}
	for i := 0; i < len(services); i++ {
		results = append(results, <-ch)
	}
	return results, nil
}

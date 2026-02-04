package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"shuvoedward/stock_data_aggregation/models"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentLoad(t *testing.T) {

	const (
		workers   = 20
		duration  = 20 * time.Second
		serverURL = "http://localhost:8080/"
	)

	var (
		errorCount   int64
		successCount int64
		wg           sync.WaitGroup
	)

	symbols := []string{
		"AAPL", "GOOGL", "MSFT", "AMZN",
		"TSLA", "NVDA", "CHSE", "UNQL", "IBM", "ABCL",
		"DOWSA", "ADFSA", "DIWOW", "WOSLW", "IIWOW",
		"SOWIOW", "SOLWO", "GNOW", "NOWNO", "TWOWS",
	}

	stop := make(chan struct{})

	for i := range workers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			client := &http.Client{
				Timeout: 5 * time.Second,
				Transport: &http.Transport{
					MaxIdleConns:        100,
					MaxIdleConnsPerHost: 100,
					MaxConnsPerHost:     100,
					IdleConnTimeout:     90 * time.Second,
				},
			}

			for {
				select {
				case <-stop:
					return
				default:
					stock := models.Stock{
						Symbol:    symbols[workerID],
						Price:     "150",
						Volume:    "1000",
						Timestamp: time.Now().UnixMicro(),
					}

					body, _ := json.Marshal(stock)
					resp, err := client.Post(serverURL, "application/json", bytes.NewReader(body))
					if err != nil {
						atomic.AddInt64(&errorCount, 1)
						log.Printf("error: %v", err)
					} else if resp.StatusCode != http.StatusOK {
						atomic.AddInt64(&errorCount, 1)
						log.Printf("status: %d", resp.StatusCode)
					} else {
						atomic.AddInt64(&successCount, 1)
					}

					// if resp.Body != nil {
					// 	resp.Body.Close()
					// }

				}
			}
		}(i)
	}

	time.Sleep(duration)
	close(stop)
	wg.Wait()

	total := successCount + errorCount
	t.Logf("Duration: %v", duration)
	t.Logf("Total requests: %d", total)
	t.Logf("Success: %d", successCount)
	t.Logf("Error: %d", errorCount)
	t.Logf("Req/sec: %.2f", float64(total/int64(duration.Seconds())))
}

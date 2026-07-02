package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"time"
)

func main() {
	api := flag.String("api", "http://localhost:8081", "push-api base url")
	count := flag.Int("count", 1, "number of campaigns to publish")
	product := flag.String("product", "iview", "product")
	flag.Parse()

	client := &http.Client{Timeout: 10 * time.Second}
	for i := 0; i < *count; i++ {
		body, _ := json.Marshal(map[string]any{
			"product": *product, "title": fmt.Sprintf("Bulk item %d", i),
			"channels": []string{"push", "live"}, "priority": "normal",
			"segment": map[string]any{"field": "product", "op": "has", "value": *product},
		})
		req, _ := http.NewRequest("POST", *api+"/v1/campaigns", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", fmt.Sprintf("bulk-%d-%d", time.Now().UnixNano(), i))
		res, err := client.Do(req)
		if err != nil {
			fmt.Printf("campaign %d error: %v\n", i, err)
			continue
		}
		res.Body.Close()
		fmt.Printf("campaign %d -> %d\n", i, res.StatusCode)
	}
}

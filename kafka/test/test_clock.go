package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"
)

type AccessLogRequest struct {
	EmployeeID   string `json:"employee_id"`
	AccessTime   string `json:"access_time"`
	Direction    string `json:"direction"`
	GateType     string `json:"gate_type"`
	GateName     string `json:"gate_name"`
	AccessResult string `json:"access_result"`
}

type EmployeeIDEntry struct {
	EmployeeID string `json:"employee_id"`
}

func readEmployeeIDs(filename string) ([]string, error) {
	bytes, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var entries []EmployeeIDEntry
	err = json.Unmarshal(bytes, &entries)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(entries))
	for i, entry := range entries {
		ids[i] = entry.EmployeeID
	}
	return ids, nil
}

func simulateGate(gateName string, employeeIDs []string, total int, wg *sync.WaitGroup) {
	defer wg.Done()

	url := os.Getenv("CLOCK_URL")
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < total; i++ {
		id := employeeIDs[i%len(employeeIDs)] // 輪流使用 ID

		request := AccessLogRequest{
			EmployeeID: id,
			AccessTime: time.Now().Format(time.RFC3339),
			// Direction:    "IN",
			Direction:    "OUT",
			GateType:     "entry",
			GateName:     gateName,
			AccessResult: "Admitted",
		}

		payload, err := json.Marshal(request)
		if err != nil {
			fmt.Printf("[%s] JSON Error: %v\n", gateName, err)
			continue
		}

		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
		if err != nil {
			fmt.Printf("[%s] Bad URL: %v\n", gateName, err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Device-Key", os.Getenv("DEVICE_KEY"))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Printf("[%s] Request failed: %v\n", gateName, err)
			continue
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusAccepted {
			fmt.Printf("[%s] HTTP %d\n", gateName, resp.StatusCode)
		}

		if i%100 == 0 {
			fmt.Printf("✅ [%s] Sent %d requests\n", gateName, i)
		}

		time.Sleep(time.Duration(r.Intn(50)) * time.Millisecond) // 模擬隨機打卡間隔
	}
}

// 用法：CLOCK_URL=http://localhost:8080/api/clock/ DEVICE_KEY=... go run test_clock.go
func main() {
	if os.Getenv("CLOCK_URL") == "" || os.Getenv("DEVICE_KEY") == "" {
		fmt.Println("請設定 CLOCK_URL 與 DEVICE_KEY")
		os.Exit(1)
	}
	employeeIDs, err := readEmployeeIDs("employee_id.json")
	if err != nil {
		fmt.Printf("Failed to read IDs: %v\n", err)
		return
	}

	gateNames := []string{
		"AZ_door_1", "AZ_door_2", "AZ_door_3", "AZ_door_4", "AZ_door_5",
		"AZ_door_6", "AZ_door_7", "AZ_door_8", "AZ_door_9", "AZ_door_10",
	}

	var wg sync.WaitGroup
	totalPerGate := 400

	for _, gate := range gateNames {
		wg.Add(1)
		go simulateGate(gate, employeeIDs, totalPerGate, &wg)
	}

	wg.Wait()
	fmt.Println("🎉 Done simulating all gates.")
}

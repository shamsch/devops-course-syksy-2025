package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"
	"syscall"
	"time"
)

var startTime time.Time

func init() {
	startTime = time.Now()
}

func getSystemStatus() string {
	uptime := time.Since(startTime).Hours()

	var stat syscall.Statfs_t
	err := syscall.Statfs("/", &stat)
	if err != nil {
		log.Printf("Error getting disk usage: %v", err)
		return ""
	}

	freeMB := (stat.Bavail * uint64(stat.Bsize)) / (1024 * 1024)

	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05Z")

	return fmt.Sprintf("%s: uptime %.2f hours, free disk in root: %d Mbytes", timestamp, uptime, freeMB)
}

func writeToVStorage(content string) {
	file, err := os.OpenFile("/vstorage/logs.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Error opening vStorage file: %v", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString(content + "\n")
	if err != nil {
		log.Printf("Error writing to vStorage: %v", err)
	}
}

func sendToStorage(content string) error {
	resp, err := http.Post("http://storage:3000/log", "text/plain", bytes.NewBufferString(content))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("storage returned status %d", resp.StatusCode)
	}

	return nil
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	record := getSystemStatus()

	writeToVStorage(record)
	err := sendToStorage(record)
	if err != nil {
		log.Printf("Error sending to storage: %v", err)
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, record)
}

func main() {
	http.HandleFunc("/status", statusHandler)

	log.Println("Service2 starting on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
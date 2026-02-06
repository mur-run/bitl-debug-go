// Package bitl provides debug utilities for Go with BitL Debug Bar integration.
package bitl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"
)

var config = struct {
	Host    string
	Port    int
	Enabled bool
}{
	Host:    "127.0.0.1",
	Port:    8765,
	Enabled: true,
}

// Configure sets the BitL debug client configuration.
func Configure(host string, port int, enabled bool) {
	config.Host = host
	config.Port = port
	config.Enabled = enabled
}

// IsEnabled returns whether BitL debugging is enabled.
func IsEnabled() bool {
	return config.Enabled
}

type payload struct {
	Type      string      `json:"type"`
	Content   interface{} `json:"content"`
	Label     string      `json:"label,omitempty"`
	File      string      `json:"file,omitempty"`
	Line      int         `json:"line,omitempty"`
	Timestamp string      `json:"timestamp"`
	Language  string      `json:"language"`
}

func getCallerInfo(skip int) (string, int) {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown", 0
	}
	return file, line
}

func send(p payload) {
	if !config.Enabled {
		return
	}

	p.Timestamp = time.Now().Format(time.RFC3339Nano)
	p.Language = "go"

	data, err := json.Marshal(p)
	if err != nil {
		return
	}

	url := fmt.Sprintf("http://%s:%d/dump", config.Host, config.Port)
	
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return // Silently ignore connection errors
	}
	defer resp.Body.Close()
}

// Dump sends a value to BitL Debug Bar.
// Returns the value for chaining.
func Dump(value interface{}, label ...string) interface{} {
	file, line := getCallerInfo(2)
	
	p := payload{
		Type:    "dump",
		Content: value,
		File:    file,
		Line:    line,
	}
	if len(label) > 0 {
		p.Label = label[0]
	}
	
	send(p)
	return value
}

// DD dumps a value and exits the program.
func DD(value interface{}, label ...string) {
	file, line := getCallerInfo(2)
	
	lbl := "🛑 DD()"
	if len(label) > 0 {
		lbl = label[0]
	}
	
	p := payload{
		Type:    "dump",
		Content: value,
		Label:   lbl,
		File:    file,
		Line:    line,
	}
	
	send(p)
	os.Exit(1)
}

// LogError logs an error to BitL Debug Bar.
func LogError(err error, label ...string) {
	if err == nil {
		return
	}
	
	file, line := getCallerInfo(2)
	
	lbl := "Error"
	if len(label) > 0 {
		lbl = label[0]
	}
	
	p := payload{
		Type: "error",
		Content: map[string]interface{}{
			"message": err.Error(),
			"type":    fmt.Sprintf("%T", err),
		},
		Label: lbl,
		File:  file,
		Line:  line,
	}
	
	send(p)
}

// LogQuery logs a database query to BitL Debug Bar.
func LogQuery(sql string, args []interface{}, durationMs float64) {
	file, line := getCallerInfo(2)
	
	p := payload{
		Type: "query",
		Content: map[string]interface{}{
			"sql":      sql,
			"bindings": args,
			"duration": durationMs,
		},
		File: file,
		Line: line,
	}
	
	send(p)
}

// LogRequest logs an HTTP request to BitL Debug Bar.
func LogRequest(method, path string, status int, durationMs float64, headers map[string]string) {
	file, line := getCallerInfo(2)
	
	// Sanitize sensitive headers
	sanitized := make(map[string]string)
	sensitive := map[string]bool{"authorization": true, "cookie": true, "x-api-key": true}
	for k, v := range headers {
		if sensitive[k] {
			sanitized[k] = "[REDACTED]"
		} else {
			sanitized[k] = v
		}
	}
	
	p := payload{
		Type: "request",
		Content: map[string]interface{}{
			"method":   method,
			"path":     path,
			"status":   status,
			"duration": durationMs,
			"headers":  sanitized,
		},
		Label: fmt.Sprintf("%s %s", method, path),
		File:  file,
		Line:  line,
	}
	
	send(p)
}

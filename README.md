# bitl-debug-go

> Debug utilities for Go with BitL Debug Bar integration.

[![Go Reference](https://pkg.go.dev/badge/github.com/mur-run/bitl-debug-go.svg)](https://pkg.go.dev/github.com/mur-run/bitl-debug-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Installation

```bash
go get github.com/mur-run/bitl-debug-go
```

## Quick Start

```go
package main

import "github.com/mur-run/bitl-debug-go"

func main() {
    // Dump a value (continues execution)
    bitl.Dump(map[string]interface{}{"user": "John", "age": 30})
    bitl.Dump(myVariable, "My Label")

    // Dump and die (stops execution)
    bitl.DD(suspiciousValue)
}
```

## Features

### Dump(value, label...)

Send a value to BitL Debug Bar. Returns the value for chaining.

```go
user := map[string]string{"name": "John", "email": "john@example.com"}
bitl.Dump(user, "Current User")

// Chain dumps
result := bitl.Dump(calculateSomething()).(int)
```

### DD(value, label...)

Dump and die - sends a value and exits the process.

```go
// Debug and stop here
bitl.DD(suspiciousValue, "Check this!")

// Code below never runs
```

### LogError(err, label...)

Log errors to BitL Debug Bar.

```go
result, err := riskyOperation()
if err != nil {
    bitl.LogError(err)
    // Handle error...
}
```

### LogQuery(sql, args, durationMs)

Log database queries with timing.

```go
start := time.Now()
rows, err := db.Query("SELECT * FROM users WHERE id = ?", 1)
duration := float64(time.Since(start).Milliseconds())

bitl.LogQuery("SELECT * FROM users WHERE id = ?", []interface{}{1}, duration)
```

## HTTP Middleware

Works with standard `net/http`:

```go
package main

import (
    "net/http"
    "github.com/mur-run/bitl-debug-go"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello World!"))
    })

    // Wrap with BitL middleware
    http.ListenAndServe(":8080", bitl.Middleware(mux))
}
```

## Configuration

```go
// Configure the BitL debug client
bitl.Configure(
    "127.0.0.1",  // host
    8765,         // port
    true,         // enabled
)

// Disable in production
bitl.Configure("127.0.0.1", 8765, os.Getenv("DEBUG") == "true")
```

## Requirements

- Go 1.21+
- BitL app running with Debug Server enabled

## License

MIT

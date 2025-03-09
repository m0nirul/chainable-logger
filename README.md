# chainable-logger

chainable-logger is a flexible Go logging library with support for customizable chained middleware. It enables developers to efficiently process, filter, or format logs while supporting multiple outputs and levels.

## Features

- **Chainable Middleware:** Compose custom chains for log processing.
- **Multiple Outputs:** Log to files, console, or any custom destination.
- **Customizable Levels:** Control verbosity with fine-grained log levels.
- **Built-in Middleware:** JSON formatting, timestamping, rate limiting, and more.

## Usage Examples

### Basic Setup

```go
package main

import (
	"github.com/yourusername/chainable-logger/logger"
	"github.com/yourusername/chainable-logger/logger/middleware"
)

func main() {
	log := logger.NewLogger()
	log.AddMiddleware(middleware.NewConsoleLogger())
	log.Info("Hello, World!")
}
```

### Using Middleware

#### JSON Formatting Middleware

Use the JSON formatter to structure logs.

```go
log.AddMiddleware(middleware.NewJSONFormatter())
log.Info("Server started")
```

#### Level Filtering Middleware

Filter logs to only include specific levels (e.g., error).

```go
log.AddMiddleware(middleware.NewLevelFilter("error"))
log.Info("This will not be logged")
log.Error("This will be logged")
```

#### Timestamp Middleware

Prepend timestamps to logs.

```go
log.AddMiddleware(middleware.NewTimestampLogger())
log.Info("Event occurred")
```

#### Environment-Based Filtering

Use environment variables to control logging dynamically (e.g., `LOG_LEVEL=debug`).

```go
log.AddMiddleware(middleware.NewEnvFilter())
log.Debug("Debug information")
```

### Contributing

Contributions are welcome! Please see `CONTRIBUTING.md` for more information.

## License

This project is licensed under the MIT License. See the LICENSE file for details.

---

For detailed API documentation, visit [GoDoc](https://pkg.go.dev/github.com/yourusername/chainable-logger).

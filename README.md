# Chainable Logger

Chainable Logger is a flexible and lightweight Go library for logging with support for customizable chained middleware. It enables developers to process, filter, and format log entries through middleware-style chaining, making it easy to extend and adjust logging behavior.

## Features
- Chainable middleware for log processing, filtering, or formatting.
- Support for multiple log outputs and customizable log levels.
- Built-in middleware for JSON formatting and rate limiting.

## Installation

```bash
# Initialize and fetch dependencies
go mod tidy
```

## Usage Example
```go
package main

import (
	"github.com/example/chainable-logger"
)

func main() {
	logger := chainablelogger.New()
	logger.Info("This is a log message")
}
```

## Contributing
Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

## License
This project is licensed under the MIT License.
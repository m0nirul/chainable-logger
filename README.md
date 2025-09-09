# Chainable Logger

Chainable Logger is a flexible Go logging library with customizable chained middleware support. It enables developers to easily extend and modify log processing pipelines for various use cases.

### Features

- Chainable middleware for log processing, filtering, or formatting.
- Support for multiple log outputs and customizable levels.
- Built-in middleware for common tasks like JSON formatting and rate limiting.

### Getting Started

To get started, install the package using:

```shell
go get github.com/yourusername/chainable-logger
```

Then, import the library and start chaining middlewares:

```go
package main

import (
    "github.com/yourusername/chainable-logger/logger"
    "github.com/yourusername/chainable-logger/logger/middleware"
)

func main() {
    log := logger.NewLogger()

    log.Use(
        middleware.Timestamp(),
        middleware.LevelFilter("INFO"),
        middleware.ConsoleOutput(),
    )

    log.Info("This is an info message with a timestamp!")
    log.Error("This is an error message.")
}
```

For more detailed usage and built-in middleware, check the documentation.

### Built-in Middleware

- **Timestamp**: Adds timestamps to log messages.
- **LevelFilter**: Filters log messages below a specified severity level.
- **ConsoleOutput**: Outputs logs to the console.
- **FileLogger**: Logs messages into a file.
- **EnvFilter**: Filters log output based on environment conditions.
- **ErrorFilter**: Processes and highlights error logs.

### Contributing

Feel free to contribute by submitting a pull request or opening an issue for discussion.

Happy logging!
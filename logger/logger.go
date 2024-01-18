package logger

type LogEntry struct {
	Message string
	Level   int
	Time    string
}

type NextHandler func(entry LogEntry)

type Middleware interface {
	Process(entry LogEntry, next NextHandler)
}

// ProcessChain processes the middleware chain for a given log entry
func ProcessChain(entry LogEntry, middleware []Middleware) {
	var next NextHandler
	next = func(entry LogEntry) {}

	for i := len(middleware) - 1; i >= 0; i-- {
		current := middleware[i]
		prevNext := next
		next = func(entry LogEntry) {
			current.Process(entry, prevNext)
		}
	}

	next(entry)
}
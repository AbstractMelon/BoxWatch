package logging

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

// ANSI color codes for terminal output
const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
)

// Log levels
const (
	LevelDebug = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

var (
	currentLevel = LevelDebug
	logger       = log.New(os.Stdout, "", 0)
)

// SetLevel sets the minimum logging level
func SetLevel(level int) {
	currentLevel = level
}

// formatTime returns a formatted timestamp
func formatTime() string {
	return time.Now().Format("15:04:05.000")
}

// getCallerInfo returns file:line of the caller
func getCallerInfo(skip int) string {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown"
	}
	// Get just the filename, not full path
	parts := strings.Split(file, "/")
	if len(parts) > 0 {
		file = parts[len(parts)-1]
	}
	return fmt.Sprintf("%s:%d", file, line)
}

// Debug logs debug messages (cyan)
func Debug(format string, args ...interface{}) {
	if currentLevel <= LevelDebug {
		msg := fmt.Sprintf(format, args...)
		caller := getCallerInfo(2)
		logger.Printf("%s[%s]%s %sDEBUG%s %s%s%s %s",
			Dim, formatTime(), Reset,
			Cyan, Reset,
			Dim, caller, Reset,
			msg)
	}
}

// Info logs informational messages (green)
func Info(format string, args ...interface{}) {
	if currentLevel <= LevelInfo {
		msg := fmt.Sprintf(format, args...)
		caller := getCallerInfo(2)
		logger.Printf("%s[%s]%s %s INFO%s %s%s%s %s",
			Dim, formatTime(), Reset,
			Green, Reset,
			Dim, caller, Reset,
			msg)
	}
}

// Warn logs warning messages (yellow)
func Warn(format string, args ...interface{}) {
	if currentLevel <= LevelWarn {
		msg := fmt.Sprintf(format, args...)
		caller := getCallerInfo(2)
		logger.Printf("%s[%s]%s %s WARN%s %s%s%s %s",
			Dim, formatTime(), Reset,
			Yellow, Reset,
			Dim, caller, Reset,
			msg)
	}
}

// Error logs error messages (red)
func Error(format string, args ...interface{}) {
	if currentLevel <= LevelError {
		msg := fmt.Sprintf(format, args...)
		caller := getCallerInfo(2)
		logger.Printf("%s[%s]%s %sERROR%s %s%s%s %s",
			Dim, formatTime(), Reset,
			Red, Reset,
			Dim, caller, Reset,
			msg)
	}
}

// Fatal logs fatal messages and exits (bold red)
func Fatal(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	caller := getCallerInfo(2)
	logger.Printf("%s[%s]%s %s%sFATAL%s %s%s%s %s",
		Dim, formatTime(), Reset,
		Bold, Red, Reset,
		Dim, caller, Reset,
		msg)
	os.Exit(1)
}

// DB logs database operations (blue)
func DB(operation, table string, details string) {
	if currentLevel <= LevelDebug {
		logger.Printf("%s[%s]%s %s   DB%s %s%-8s%s %s%s%s %s",
			Dim, formatTime(), Reset,
			Blue, Reset,
			Bold, operation, Reset,
			Magenta, table, Reset,
			details)
	}
}

// WS logs WebSocket events (magenta)
func WS(event string, format string, args ...interface{}) {
	if currentLevel <= LevelDebug {
		details := fmt.Sprintf(format, args...)
		logger.Printf("%s[%s]%s %s   WS%s %s%-12s%s %s",
			Dim, formatTime(), Reset,
			Magenta, Reset,
			Bold, event, Reset,
			details)
	}
}

// HTTP request logging

// ResponseWriter wrapper to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(b)
	rw.size += size
	return size, err
}

// Hijack implements http.Hijacker interface for WebSocket support
func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("ResponseWriter does not implement http.Hijacker")
}

// Flush implements http.Flusher interface
func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// statusColor returns the appropriate color for HTTP status codes
func statusColor(code int) string {
	switch {
	case code >= 500:
		return Red
	case code >= 400:
		return Yellow
	case code >= 300:
		return Cyan
	case code >= 200:
		return Green
	default:
		return White
	}
}

// methodColor returns color for HTTP methods
func methodColor(method string) string {
	switch method {
	case "GET":
		return Green
	case "POST":
		return Blue
	case "PUT":
		return Yellow
	case "DELETE":
		return Red
	case "OPTIONS":
		return Dim
	default:
		return White
	}
}

// RequestLogger is middleware that logs HTTP requests with timing
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Skip logging for static files (unless error)
		isStatic := !strings.HasPrefix(r.URL.Path, "/api") && !strings.HasPrefix(r.URL.Path, "/ws")

		// Wrap response writer to capture status
		wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}

		// Process request
		next.ServeHTTP(wrapped, r)

		// Calculate duration
		duration := time.Since(start)

		// Skip successful static file requests
		if isStatic && wrapped.statusCode < 400 {
			return
		}

		// Format duration
		var durationStr string
		if duration < time.Millisecond {
			durationStr = fmt.Sprintf("%dµs", duration.Microseconds())
		} else if duration < time.Second {
			durationStr = fmt.Sprintf("%dms", duration.Milliseconds())
		} else {
			durationStr = fmt.Sprintf("%.2fs", duration.Seconds())
		}

		// Log the request
		logger.Printf("%s[%s]%s %s%s%-7s%s %s%3d%s %s%-8s%s %s",
			Dim, formatTime(), Reset,
			methodColor(r.Method), Bold, r.Method, Reset,
			statusColor(wrapped.statusCode), wrapped.statusCode, Reset,
			Dim, durationStr, Reset,
			r.URL.Path)

		// Log slow requests as warnings
		if duration > 500*time.Millisecond {
			Warn("Slow request: %s %s took %s", r.Method, r.URL.Path, durationStr)
		}

		// Log errors with more detail
		if wrapped.statusCode >= 400 {
			Warn("Request failed: %s %s -> %d (client: %s)",
				r.Method, r.URL.Path, wrapped.statusCode, r.RemoteAddr)
		}
	})
}

// StartupBanner prints a nice startup banner
func StartupBanner(port string) {
	banner := `
%s╔════════════════════════════════════════════════════════════════════════════╗
║                                                                 	     ║
║   %s██████╗  ██████╗ ██╗  ██╗██╗    ██╗ █████╗ ████████╗ ██████╗██╗  ██╗%s     ║
║   %s██╔══██╗██╔═══██╗╚██╗██╔╝██║    ██║██╔══██╗╚══██╔══╝██╔════╝██║  ██║%s     ║
║   %s██████╔╝██║   ██║ ╚███╔╝ ██║ █╗ ██║███████║   ██║   ██║     ███████║%s     ║
║   %s██╔══██╗██║   ██║ ██╔██╗ ██║███╗██║██╔══██║   ██║   ██║     ██╔══██║%s     ║
║   %s██████╔╝╚██████╔╝██╔╝ ██╗╚███╔███╔╝██║  ██║   ██║   ╚██████╗██║  ██║%s     ║
║   %s╚═════╝  ╚═════╝ ╚═╝  ╚═╝ ╚══╝╚══╝ ╚═╝  ╚═╝   ╚═╝    ╚═════╝╚═╝  ╚═╝%s     ║
║                                                          		     ║
║   			%sCombat Robot Event Management System%s                 ║
║                                                          		     ║
╚════════════════════════════════════════════════════════════════════════════╝%s

`
	fmt.Printf(banner,
		Cyan,
		Yellow, Cyan,
		Yellow, Cyan,
		Yellow, Cyan,
		Yellow, Cyan,
		Yellow, Cyan,
		Yellow, Cyan,
		Green, Cyan,
		Reset)

	Info("Server starting on %shttp://localhost:%s%s", Bold, port, Reset)
	Info("Database: %s./data/boxwatch.db%s", Dim, Reset)
	Info("WebSocket: %sws://localhost:%s/ws%s", Dim, port, Reset)
	fmt.Println()
}

// Section prints a section header for organized logging
func Section(title string) {
	fmt.Printf("\n%s%s══ %s ══%s\n", Bold, Cyan, title, Reset)
}

// Success logs a success message with checkmark
func Success(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	logger.Printf("%s[%s]%s %s  ✓  %s %s",
		Dim, formatTime(), Reset,
		Green, Reset,
		msg)
}

// Failure logs a failure message with X
func Failure(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	logger.Printf("%s[%s]%s %s  ✗  %s %s",
		Dim, formatTime(), Reset,
		Red, Reset,
		msg)
}

// Event logs application events with context
func Event(eventType, entityType, entityID string, format string, args ...interface{}) {
	details := fmt.Sprintf(format, args...)
	logger.Printf("%s[%s]%s %sEVENT%s %s%-12s%s %s%s%s:%s %s",
		Dim, formatTime(), Reset,
		Magenta, Reset,
		Bold, eventType, Reset,
		Cyan, entityType, Reset, entityID,
		details)
}

// Timer helps measure operation duration
type Timer struct {
	name  string
	start time.Time
}

// NewTimer creates a new timer
func NewTimer(name string) *Timer {
	return &Timer{name: name, start: time.Now()}
}

// Stop stops the timer and logs the duration
func (t *Timer) Stop() time.Duration {
	duration := time.Since(t.start)
	Debug("%s completed in %v", t.name, duration)
	return duration
}

// StopWithThreshold logs warning if duration exceeds threshold
func (t *Timer) StopWithThreshold(threshold time.Duration) time.Duration {
	duration := time.Since(t.start)
	if duration > threshold {
		Warn("%s took %v (threshold: %v)", t.name, duration, threshold)
	} else {
		Debug("%s completed in %v", t.name, duration)
	}
	return duration
}

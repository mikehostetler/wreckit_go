package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Level represents log level
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// Logger is a simple structured logger
type Logger struct {
	out    io.Writer
	err    io.Writer
	level  Level
	quiet  bool
	debug  bool
	json   bool
}

// New creates a new logger
func New(verbose, quiet, debug bool) *Logger {
	level := LevelInfo
	if verbose {
		level = LevelDebug
	}

	return &Logger{
		out:   os.Stdout,
		err:   os.Stderr,
		level: level,
		quiet: quiet,
		debug: debug,
		json:  false,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.debug || l.level <= LevelDebug {
		l.log(LevelDebug, format, args...)
	}
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	if !l.quiet {
		l.log(LevelInfo, format, args...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(LevelWarn, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(LevelError, format, args...)
}

// log logs a message at the given level
func (l *Logger) log(level Level, format string, args ...interface{}) {
	var levelStr string
	var out io.Writer

	switch level {
	case LevelDebug:
		levelStr = "DEBUG"
		out = l.out
	case LevelInfo:
		levelStr = "INFO"
		out = l.out
	case LevelWarn:
		levelStr = "WARN"
		out = l.err
	case LevelError:
		levelStr = "ERROR"
		out = l.err
	}

	message := fmt.Sprintf(format, args...)

	if l.json {
		// Structured JSON output
		fmt.Fprintf(out, `{"level":"%s","message":"%s"}`+"\n", levelStr, message)
	} else {
		// Human-readable output
		fmt.Fprintf(out, "[%s] %s\n", levelStr, message)
	}
}

// SetOutput sets the output writer
func (l *Logger) SetOutput(w io.Writer) {
	l.out = w
}

// SetErrorOutput sets the error output writer
func (l *Logger) SetErrorOutput(w io.Writer) {
	l.err = w
}

// IsQuiet returns true if quiet mode is enabled
func (l *Logger) IsQuiet() bool {
	return l.quiet
}

// IsDebug returns true if debug mode is enabled
func (l *Logger) IsDebug() bool {
	return l.debug
}

// Printf formats and writes to stdout (for direct output)
func (l *Logger) Printf(format string, args ...interface{}) {
	if !l.quiet {
		fmt.Fprintf(l.out, format, args...)
	}
}

// Println writes a line to stdout
func (l *Logger) Println(args ...interface{}) {
	if !l.quiet {
		fmt.Fprintln(l.out, args...)
	}
}

// Print lines of text
func (l *Logger) Print(text string) {
	if !l.quiet {
		fmt.Fprint(l.out, text)
	}
}

// Output writes a raw line (used for agent output)
func (l *Logger) Output(line string) {
	if !l.quiet {
		fmt.Fprintln(l.out, strings.TrimRight(line, "\r\n"))
	}
}

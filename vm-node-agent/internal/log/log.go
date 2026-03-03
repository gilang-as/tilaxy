package log

import (
	"log"
	"os"
)

var (
	// Info logger for informational messages
	Info *log.Logger
	// Error logger for error messages
	Error *log.Logger
	// Debug logger for debug messages
	Debug *log.Logger
)

func init() {
	Info = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
	Error = log.New(os.Stderr, "[ERROR] ", log.LstdFlags|log.Lshortfile)
	Debug = log.New(os.Stdout, "[DEBUG] ", log.LstdFlags|log.Lshortfile)
}

package log

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

func (l *jsonLogger) Writer(sev Severity) io.Writer {
	// is this logger configured to log at the provided severity?
	if sev >= l.sev {
		return l.w
	}
	return nil
}

func (l *jsonLogger) SetSeverity(sev Severity) {
	l.sev = sev
}

func (l *jsonLogger) GetSeverity() Severity {
	return l.sev
}

// consoleLogger is a type of writerLogger that sends messages to the standard output.
type jsonLogger struct {
	*writerLogger // provides Writer() through embedding
}

func NewJsonConsoleLogger(conf Config) (Logger, error) {
	sev, err := SeverityFromString(conf.Severity)
	if err != nil {
		return nil, err
	}
	return &jsonLogger{&writerLogger{sev, os.Stdout}}, nil
}

func (l *jsonLogger) FormatMessage(sev Severity, caller *CallerInfo, format string, args ...interface{}) string {
	var message = map[string]interface{}{
		"timestamp":  time.Now().UTC().Format(time.StampMilli),
		"appname":    appname,
		"severity":   sev,
		"pid":        pid,
		"filename":   caller.FileName,
		"linenumber": caller.LineNo,
		"function":   caller.FuncName,
		"message":    fmt.Sprintf(format, args...),
	}
	bytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Sprintf("{\"error\":\"%s\"}", err)
	}
	return fmt.Sprintf("%s", bytes)
}

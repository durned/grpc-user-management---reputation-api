package logger

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"runtime"
	"strings"

	"github.com/google/uuid"
)

const LevelFatal slog.Level = slog.Level(12)

type CustomHandler struct {
	Default slog.Handler
}

func (h *CustomHandler) ToLogger() *slog.Logger {
	return slog.New(h)
}

func (h *CustomHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return l >= slog.LevelDebug
}

func (h *CustomHandler) Handle(ctx context.Context, r slog.Record) error {
	var (
		prefix    string
		location  string
		timestamp = fmt.Sprint("[", r.Time.Format("2006-01-02 15:04:05.000"), "]")
		trace     = fmt.Sprintf("[trace-id:%s]", uuid.New().String())
	)
	// temporarily shortened
	trace = ""

	_, file, line, ok := runtime.Caller(3)
	if !ok {
		Custom.Error("could not get runtime info on the source")
		file = "unknown"
		line = 0
	}
	/*
		function := runtime.FuncForPC(pc).Name()

		splitFunc := strings.Split(function, "/")
		function = splitFunc[len(splitFunc)-1]
	*/

	if i := strings.Index(file, "about-me-bot"); file == "unknown" || i == -1 {
		location = fmt.Sprint("./", file, ":", fmt.Sprint(line))
	} else {
		location = fmt.Sprint("./", file[i:], ":", fmt.Sprint(line))
	}

	switch r.Level {
	case slog.LevelDebug:
		prefix = DbgColor("DEBUG")
	case slog.LevelInfo:
		prefix = Cyan("INFO")
	case slog.LevelWarn:
		prefix = Yellow("WARNING")
	case slog.LevelError:
		prefix = Red("ERROR")
	case LevelFatal:
		defer os.Exit(1)
		prefix = DarkRed("FATAL")
	default:
		h.Default.Handle(ctx, r)
		return errors.New("unknown level")
	}

	prefix += " "

	log.New(os.Stderr, prefix, 0).Println(trace, location, timestamp, r.Message)

	return nil
}

func (h *CustomHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &CustomHandler{h.Default.WithAttrs(attrs)}
}

func (h *CustomHandler) WithGroup(name string) slog.Handler {
	return &CustomHandler{h.Default.WithGroup(name)}
}

var (
	DefaultHandler = slog.Default().Handler()

	Custom = slog.New(&CustomHandler{Default: DefaultHandler})
)

package logger

import (
	"log/slog"
	"os"
)

var Log *slog.Logger

func Init() {
	handle := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: false,
	})
	Log = slog.New(handle)

	slog.SetDefault(Log)
}

package log

import (
	"log/slog"
	"os"
	"time"

	"github.com/ogen-go/ogen/middleware"
)

var Logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

func Fatal(msg string, err error) {
	Logger.Error(msg, "error", err)
	os.Exit(1)
}

func Middleware(req middleware.Request, next middleware.Next) (middleware.Response, error) {
	start := time.Now()
	res, err := next(req)

	attrs := []any{
		"operation", req.OperationName,
		"method", req.Raw.Method,
		"path", req.Raw.URL.Path,
		"duration", time.Since(start),
	}
	if err != nil {
		Logger.Error("request failed", append(attrs, "error", err)...)

		return res, err
	}
	Logger.Info("request", attrs...)

	return res, nil
}

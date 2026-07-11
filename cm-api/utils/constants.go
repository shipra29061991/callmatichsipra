package utils

import (
	"log/slog"
	"os"
)

func GetLogOptions() *slog.HandlerOptions {
	return &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}
}

var Logger = slog.New(slog.NewJSONHandler(os.Stdout, GetLogOptions())).With("pkg", "utils")

func GetLogger(pkg *string, logOptions *slog.HandlerOptions) *slog.Logger {

	if pkg != nil {
		var logger = slog.New(slog.NewJSONHandler(os.Stdout, logOptions)).With("pkg", pkg)

		return logger

	} else {
		var logger = slog.New(slog.NewJSONHandler(os.Stdout, logOptions))

		return logger

	}

}

// RedirectURL, ok := os.LookupEnv("REDIRECT_URL")
// if !ok {
//     RedirectURL = "default-value"
// }

// var ES_Url = os.Getenv("ES_URL")

// var PrometheusURL = os.Getenv("PROMETHEUS_URL")

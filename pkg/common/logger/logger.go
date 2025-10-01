package logger

import (
	"github.com/rs/zerolog"
	"os"
)

var Log zerolog.Logger

func Init(app string) {
	l := zerolog.New(os.Stdout).With().Str("app", app).Timestamp().Logger()
	Log = l
}

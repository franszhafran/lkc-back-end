package log

import (
	"os"

	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
)

var logger zerolog.Logger

func InitLogger() zerolog.Logger {
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack

	logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).
		With().
		Timestamp().
		Logger().
		Level(zerolog.DebugLevel)

	return logger
}

func Info(msg string) {
	logger.Info().Msg(msg)
}

func Warning(msg string) {
	logger.Warn().Msg(msg)
}

func Error(err error, msg string) {
	logger.Error().Stack().Err(errors.Wrap(err, "")).Msg(msg)
}

func Success(msg string) {
	logger.Info().Str("status", "success").Msg(msg)
}

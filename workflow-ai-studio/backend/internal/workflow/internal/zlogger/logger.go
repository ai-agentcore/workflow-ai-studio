// Package zlogger preserves the extracted code's logging API without application configuration.
package zlogger

import "github.com/rs/zerolog"

type Logger = zerolog.Logger

func Global() Logger                     { return zerolog.Nop() }
func NewTestLogger(_ interface{}) Logger { return zerolog.Nop() }

type Config struct{}

func DefaultConfig() *Config                     { return &Config{} }
func NewZerologLogger(_ *Config) (Logger, error) { return zerolog.Nop(), nil }

func NewQuietTestLogger() Logger { return zerolog.Nop() }

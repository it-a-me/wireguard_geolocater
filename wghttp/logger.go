package wghttp

import (
	"fmt"
	"log/slog"

	"golang.zx2c4.com/wireguard/device"
)

func levelWrapper(l func(msg string, args ...any), extraArgs ...any) func(format string, args ...any) {
	return func(format string, args ...any) {
		l(fmt.Sprintf(format, args...), extraArgs...)
	}
}

func newLogger(config string, logger *slog.Logger) *device.Logger {
	return new(device.Logger{
		Verbosef: levelWrapper(logger.Debug, "config", config),
		Errorf:   levelWrapper(logger.Error, "config", config),
	})
}

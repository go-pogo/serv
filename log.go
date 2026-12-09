// Copyright (c) 2021, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package serv

import (
	"io"
	"log"
	"log/slog"
	"net/http"
)

// Logger logs a [Server]'s lifecycle events.
type Logger interface {
	RequestErrorLogger
	ErrorLoggerProvider

	LogServerStart(name, addr string)
	LogServerStartTLS(name, addr, certFile, keyFile string)
	LogServerShutdown(name string)
	LogServerClose(name string)
}

type RequestErrorLogger interface {
	LogError(req *http.Request, err error)
}

type ErrorLoggerProvider interface {
	ErrorLogger() *log.Logger
}

type logger struct {
	*slog.Logger
	errLogger *log.Logger
}

const panicNilSlogger = "serv.NewLogger: slog.Logger should not be nil"

// NewLogger returns a [Logger] that uses a [slog.Logger] to log the
// [Server]'s lifecycle events.
func NewLogger(l *slog.Logger) Logger {
	if l == nil {
		panic(panicNilSlogger)
	}
	return newLogger(l)
}

// DefaultLogger returns an [ErrorLogger] that uses [slog.Default] to log the
// [Server]'s lifecycle events.
func DefaultLogger() Logger { return newLogger(slog.Default()) }

func newLogger(l *slog.Logger) *logger {
	return &logger{
		Logger:    l,
		errLogger: slogErrorLogger(l), // todo: lazy var sync.OnceValue/sync.Once
	}
}

func (l *logger) ErrorLogger() *log.Logger { return l.errLogger }

func (l *logger) LogServerStart(name, addr string) {
	l.Info("server starting",
		slog.String("name", name),
		slog.String("addr", addr),
	)
}

func (l *logger) LogServerStartTLS(name, addr, certFile, keyFile string) {
	l.Info("server starting using TLS",
		slog.String("name", name),
		slog.String("addr", addr),
		slog.String("cert_file", certFile),
		slog.String("key_file", keyFile),
	)
}

func (l *logger) LogServerShutdown(name string) {
	l.Info("server shutting down", slog.String("name", name))
}

func (l *logger) LogServerClose(name string) {
	l.Info("server closing", slog.String("name", name))
}

// LogError logs any non-nil error together with the provided [http.Request]'s
// Method, Proto, RequestURI and RemoteAddr fields as attributes.
// Additional attributes that are logged are the server's name, handler's name
// and id of the request, when any of these are available from the provided
// context.
func (l *logger) LogError(req *http.Request, err error) {
	if err == nil {
		return
	}

	ctx := req.Context()
	if !l.Handler().Enabled(ctx, slog.LevelError) {
		return
	}

	attrs := make([]slog.Attr, 0, 5)
	attrs = append(attrs, slog.Any("err", err))

	if info := InfoFromContext(ctx); info != nil {
		attrs = append(attrs, slog.Attr{
			Key:   "serv",
			Value: info.LogValue(),
		})
	}

	// keep matching attributes in sync with accesslog.logger.LogAccess!
	attrs = append(attrs, slog.GroupAttrs("request",
		slog.String("method", req.Method),
		slog.String("proto", req.Proto),
		slog.String("uri", RequestURI(req)),
		slog.String("remote_addr", RemoteAddr(req)),
	))

	l.LogAttrs(ctx, slog.LevelError, "request handler error", attrs...)
}

// NopLogger returns a [Logger] that discards logging.
func NopLogger() Logger { return new(nopLogger) }

type nopLogger struct{}

func (l *nopLogger) ErrorLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}

func (*nopLogger) LogServerStart(_, _ string)          {}
func (*nopLogger) LogServerStartTLS(_, _, _, _ string) {}
func (*nopLogger) LogServerShutdown(string)            {}
func (*nopLogger) LogServerClose(string)               {}

func (*nopLogger) LogError(_ *http.Request, _ error) {}

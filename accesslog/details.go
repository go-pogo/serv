// Copyright (c) 2023, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package accesslog

import (
	"log/slog"
	"time"

	"github.com/go-pogo/serv"
)

// Details are collected using [NewHandler] and contain additional details of a
// request and it's corresponding response.
type Details struct {
	serv.Info

	UserAgent string

	// StatusCode is the first http response code passed to the
	// [http.ResponseWriter.WriteHeader]. See [httpsnoop.Metrics] for additional
	// information.
	StatusCode int
	// StartTime is the time the request was received.
	StartTime time.Time
	// Duration is the time it took to execute the handler.
	Duration time.Duration
	// BytesWritten is the number of bytes successfully written by the
	// [http.ResponseWriter.Write] or [http.ResponseWriter.ReadFrom] functions.
	// See [httpsnoop.Metrics] for additional information.
	BytesWritten int64
	// RequestCount is the amount of open requests during the execution of the
	// handler.
	RequestCount int64
}

func (d Details) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Attr{
			Key:   "serv",
			Value: d.Info.LogValue(),
		},
		slog.Int("status_code", d.StatusCode),
		slog.Int64("bytes_written", d.BytesWritten),
		slog.Duration("duration", d.Duration),
		slog.Int64("requests", d.RequestCount),
	)
}

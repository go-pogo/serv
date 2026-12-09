// Copyright (c) 2026, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package httperr

import (
	"net/http"
)

type ErrorHandler interface {
	HandleError(w http.ResponseWriter, r *http.Request, err error)
}

type ErrorHandlerFunc func(w http.ResponseWriter, r *http.Request, err error)

// HandleError calls fn(w, r, err).
func (fn ErrorHandlerFunc) HandleError(w http.ResponseWriter, r *http.Request, err error) {
	fn(w, r, err)
}

const panicNilNextHandler = "httperr: next handler should not be nil"

// HandleError returns an [http.Handler] which wraps the [Handler] next and
// handles any returned errors using the provided [ErrorHandlerFunc].
func HandleError(next Handler, handleErr ErrorHandlerFunc) http.Handler {
	if next == nil {
		panic(panicNilNextHandler)
	}
	if handleErr == nil {
		handleErr = func(_ http.ResponseWriter, _ *http.Request, err error) {
			panic(err)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := next.ServeHTTPError(w, r); err != nil {
			handleErr.HandleError(w, r, err)
		}
	})
}

// Log returns an [ErrorHandlerFunc] and accepts a log function which matches
// the signature of [serv.RequestErrorLogger.LogError].
func Log(log func(req *http.Request, err error)) ErrorHandlerFunc {
	return func(_ http.ResponseWriter, r *http.Request, err error) {
		log(r, err)
	}
}

// Package utils provides error handling and stream copying helpers
package utils

import (
	"errors"
	"io"
	"log/slog"
	"net"

	"github.com/ArditZubaku/slow-proxy/link"
)

func HandleErr(err error, attrs ...any) {
	if err != nil && !errors.Is(err, net.ErrClosed) {
		allAttrs := append([]any{"error", err.Error()}, attrs...)
		slog.Error("Error occurred", allAttrs...)
		return
	}
}

type intNum interface {
	~int | ~int64
}

func HandleWriteErr[T intNum](n T, err error, attrs ...any) {
	HandleErr(err, attrs...)

	if n == 0 {
		allAttrs := append([]any{"reason", "EOF or empty stream", "bytes", int64(n)}, attrs...)
		slog.Debug("No data copied", allAttrs...)
	} else {
		allAttrs := append([]any{"bytes", int64(n)}, attrs...)
		slog.Debug("Data copied", allAttrs...)
	}
}

func CloseOrLog(closer io.Closer, attrs ...any) {
	if err := closer.Close(); err != nil {
		HandleErr(err, attrs...)
	}
}

func IOCopy(dst io.Writer, src io.Reader, connID uint64, direction string) {
	attrs := []any{
		"conn_id", connID,
		"direction", direction,
	}

	slog.Debug("Starting I/O copy", attrs...)

	n, err := io.Copy(dst, src)
	HandleWriteErr(n, err, attrs...)

	// Once we done copying into the stream let's propagate EOF so we close all the way up
	if dst, ok := dst.(*link.Link); ok {
		eofAttrs := append(attrs, "action", "write_eof")
		slog.Debug("Propagating EOF through link", eofAttrs...)
		_, writeErr := dst.Write([]byte(io.EOF.Error()))
		HandleErr(writeErr, eofAttrs...)
	}

	completeAttrs := append(attrs, "total_bytes", n)
	slog.Debug("I/O copy completed", completeAttrs...)
}

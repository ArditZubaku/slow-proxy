// Package utils provides error handling and stream copying helpers
package utils

import (
	"errors"
	"io"
	"log/slog"
	"net"

	"github.com/ArditZubaku/slow-proxy/link"
)

func HandleErr(err error) {
	if err != nil && !errors.Is(err, net.ErrClosed) {
		slog.Error(err.Error())
		return
	}
}

type intNum interface {
	~int | ~int64
}

func HandleWriteErr[T intNum](n T, err error) {
	HandleErr(err)

	if n == 0 {
		slog.Debug("Nothing was copied", slog.String("reason", "Probably because of EOF"))
	}
}

func CloseOrLog(closer io.Closer) {
	if err := closer.Close(); err != nil {
		HandleErr(err)
	}
}

func IOCopy(dst io.Writer, src io.Reader) {
	HandleWriteErr(io.Copy(dst, src))
	// Once we done copying into the stream let's propagate EOF so we close all the way up
	if dst, ok := dst.(*link.Link); ok {
		HandleWriteErr(dst.Write([]byte(io.EOF.Error())))
	}
}

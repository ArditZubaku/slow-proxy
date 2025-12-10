// Package echo provides an echoing server that responds with a Hello World no matter what you send
package echo

import (
	"log/slog"
	"net"
	"sync/atomic"

	"github.com/ArditZubaku/slow-proxy/utils"
)

var echoConnCounter atomic.Uint64

func Server() {
	slog.Info("Starting echo server", slog.String("listen_addr", "localhost:8080"))

	listener, err := net.Listen("tcp4", "localhost:8080")
	utils.HandleErr(
		err,
		"action", "listen",
	)
	defer utils.CloseOrLog(listener)

	slog.Info("Echo server listening", slog.String("address", listener.Addr().String()))

	for {
		conn, err := listener.Accept()
		utils.HandleErr(
			err,
			"action", "accept",
		)

		connID := echoConnCounter.Add(1)
		slog.Info(
			"Echo server connection accepted",
			"conn_id", connID,
			"remote_addr", conn.RemoteAddr().String(),
		)

		go func(conn net.Conn, connID uint64) {
			defer utils.CloseOrLog(
				conn,
				"conn_id", connID,
			)

			response := []byte("Hello World\n")
			n, err := conn.Write(response)
			utils.HandleWriteErr(
				n,
				err,
				"conn_id", connID,
				"action", "write_response",
				"response_bytes", len(response),
			)

			slog.Info(
				"Echo response sent",
				"conn_id", connID,
				"bytes_written", n,
			)

			err = conn.Close()
			utils.HandleErr(
				err,
				"conn_id", connID,
				"action", "close",
			)
		}(conn, connID)
	}
}

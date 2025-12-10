package main

import (
	"log/slog"
	"net"
	"sync/atomic"

	"github.com/ArditZubaku/slow-proxy/echo"
	"github.com/ArditZubaku/slow-proxy/link"
	"github.com/ArditZubaku/slow-proxy/utils"
)

// TODO: Add a visualising README.md

var connectionCounter atomic.Uint64

const (
	listenAddr   = "0.0.0.0:1337"
	upstreamAddr = "localhost:8080"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelInfo)

	slog.Info(
		"Starting slow proxy server",
		"listen_addr", listenAddr,
		"upstream_addr", upstreamAddr,
	)

	go echo.Server()

	listener, err := net.Listen("tcp4", listenAddr)
	utils.HandleErr(
		err,
		"action", "listen",
	)
	defer utils.CloseOrLog(listener)

	slog.Info(
		"Proxy server listening",
		"address", listener.Addr().String(),
	)

	for {
		downstreamConn, err := listener.Accept()
		utils.HandleErr(
			err,
			"action", "accept",
		)

		connID := connectionCounter.Add(1)
		slog.Info(
			"New connection accepted",
			"conn_id", connID,
			"remote_addr", downstreamConn.RemoteAddr().String(),
		)

		// spin up a goroutine per connection to handle
		go func(downstreamConn net.Conn, connID uint64) {
			defer utils.CloseOrLog(downstreamConn)

			upstreamConn, err := net.Dial("tcp4", "localhost:8080")
			utils.HandleErr(
				err,
				"conn_id", connID,
				"action", "dial_upstream",
			)
			defer utils.CloseOrLog(
				upstreamConn,
				"conn_id", connID,
			)

			slog.Info(
				"Upstream connection established",
				"conn_id", connID,
				"upstream_addr", upstreamConn.RemoteAddr().String(),
			)

			upstreamLink := link.New()
			// client -> downstreamConn -> upstreamLink -> upstreamConn -> echoServer
			go func() {
				utils.IOCopy(upstreamLink, downstreamConn, connID, "downstream->upstreamLink")
				slog.Info(
					"Downstream to upstream link closed",
					"conn_id", connID,
					"direction", "downstream->upstreamLink",
				)
			}()
			go func() {
				utils.IOCopy(upstreamConn, upstreamLink, connID, "upstreamLink->upstream")
				slog.Info(
					"Upstream link to upstream connection closed",
					"conn_id", connID,
					"direction", "upstreamLink->upstream",
				)
			}()

			downstreamLink := link.New()
			// client <- downstreamConn <- downstreamLink <- upstreamConn <- echoServer
			go func() {
				utils.IOCopy(downstreamLink, upstreamConn, connID, "upstream->downstreamLink")
				slog.Info(
					"Upstream to downstream link closed",
					"conn_id", connID,
					"direction", "upstream->downstreamLink",
				)
			}()
			func() {
				utils.IOCopy(downstreamConn, downstreamLink, connID, "downstreamLink->downstream")
				slog.Info(
					"Downstream link to downstream connection closed",
					"conn_id", connID,
					"direction", "downstreamLink->downstream",
				)
			}()
		}(downstreamConn, connID)
	}
}

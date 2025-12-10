package main

import (
	"log/slog"
	"net"

	"github.com/ArditZubaku/slow-proxy/echo"
	"github.com/ArditZubaku/slow-proxy/link"
	"github.com/ArditZubaku/slow-proxy/utils"
)

// TODO: Improve logging
// TODO: Add a visualising README.md

func main() {
	slog.SetLogLoggerLevel(slog.LevelInfo)

	go echo.Server()

	listener, err := net.Listen("tcp4", "0.0.0.0:1337")
	utils.HandleErr(err)
	defer utils.CloseOrLog(listener)

	for {
		downstreamConn, err := listener.Accept()
		utils.HandleErr(err)

		// spin up a goroutine per connection to handle
		go func(downstreamConn net.Conn) {
			defer utils.CloseOrLog(downstreamConn)

			upstreamConn, err := net.Dial("tcp4", "localhost:8080")
			utils.HandleErr(err)
			defer utils.CloseOrLog(upstreamConn)

			upstreamLink := link.New()
			// client -> downstreamConn -> upstreamLink -> upstreamConn -> echoServer
			go func() {
				utils.IOCopy(upstreamLink, downstreamConn)
				slog.Info("downstreamConn -> upstreamLink closed")
			}()
			go func() {
				utils.IOCopy(upstreamConn, upstreamLink)
				slog.Info("upstreamLink -> upstreamConn closed")
			}()

			downstreamLink := link.New()
			// client <- downstreamConn <- downstreamLink <- upstreamConn <- echoServer
			go func() {
				utils.IOCopy(downstreamLink, upstreamConn)
				slog.Info("upstreamConn -> downstreamLink closed")
			}()
			func() {
				utils.IOCopy(downstreamConn, downstreamLink)
				slog.Info("downstreamLink -> downstreamConn closed")
			}()
		}(downstreamConn)
	}
}

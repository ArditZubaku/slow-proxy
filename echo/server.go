// Package echo provides an echoing server that responds with a Hello World no matter what you send
package echo

import (
	"net"

	"github.com/ArditZubaku/slow-proxy/utils"
)

func Server() {
	listener, err := net.Listen("tcp4", "localhost:8080")
	utils.HandleErr(err)
	defer utils.CloseOrLog(listener)

	for {
		conn, err := listener.Accept()
		utils.HandleErr(err)
		utils.HandleWriteErr(conn.Write([]byte("Hello World\n")))
		utils.HandleErr(conn.Close())
	}
}

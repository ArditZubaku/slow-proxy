// Package link provides a pipe-like Link between two streams
package link

import (
	"io"
	"log/slog"
	"time"
)

type Link struct {
	dataChannel chan []byte
	latency     time.Duration
}

func New() *Link {
	link := new(Link)
	link.dataChannel = make(chan []byte)
	link.latency = time.Second

	slog.Debug(
		"Link created",
		"latency", link.latency,
	)

	return link
}

func (l *Link) Read(b []byte) (int, error) {
	data := <-l.dataChannel
	if string(data) == io.EOF.Error() {
		// We done - close the channel
		close(l.dataChannel)
		slog.Debug("Link received EOF, closing channel")
		//  propagate EOF so the other connections close as well
		return 0, io.EOF
	}

	slog.Debug(
		"Link applying latency",
		"latency", l.latency,
		"data_size", len(data),
	)

	time.Sleep(l.latency)

	n := copy(b, data)
	slog.Debug(
		"Link read completed",
		"bytes_read", n,
		"data_size", len(data),
	)

	return n, nil
}

func (l *Link) Write(b []byte) (int, error) {
	slog.Debug(
		"Link write",
		"bytes", len(b),
	)

	l.dataChannel <- b
	return len(b), nil
}

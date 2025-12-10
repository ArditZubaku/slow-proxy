// Package link provides a pipe-like Link between two streams
package link

import (
	"io"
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

	return link
}

func (l *Link) Read(b []byte) (int, error) {
	data := <-l.dataChannel
	if string(data) == io.EOF.Error() {
		// We done - close the channel
		close(l.dataChannel)
		//  propagate EOF so the other connections close as well
		return 0, io.EOF
	}

	time.Sleep(l.latency)

	return copy(b, data), nil
}

func (l *Link) Write(b []byte) (int, error) {
	l.dataChannel <- b
	return len(b), nil
}

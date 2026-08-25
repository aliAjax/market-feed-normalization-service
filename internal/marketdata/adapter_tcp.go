package marketdata

import (
	"bufio"
	"context"
	"net"
	"strings"
)

type TCPSource struct {
	Addr    string
	Handler func(context.Context, []byte) error
}

func (t TCPSource) Run(ctx context.Context) error {
	ln, e := net.Listen("tcp", t.Addr)
	if e != nil {
		return e
	}
	defer ln.Close()
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			_ = ln.Close()
		case <-stop:
		}
	}()
	for {
		c, e := ln.Accept()
		if e != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				continue
			}
		}
		go func() {
			defer c.Close()
			s := bufio.NewScanner(c)
			for s.Scan() {
				if t.Handler != nil {
					_ = t.Handler(ctx, []byte(strings.TrimSpace(s.Text())))
				}
			}
		}()
	}
}

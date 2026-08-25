package main

import (
	"flag"
	"fmt"
	"net"
	"time"
)

func main() {
	addr := flag.String("addr", ":9878", "FIX address")
	flag.Parse()
	ln, e := net.Listen("tcp", *addr)
	if e != nil {
		panic(e)
	}
	defer ln.Close()
	fmt.Println("FIX simulator listening", *addr)
	for {
		c, e := ln.Accept()
		if e != nil {
			continue
		}
		go func() {
			defer c.Close()
			fmt.Fprint(c, "8=FIX.4.4\x0135=A\x0149=SIMULATOR\x0156=NORMALIZER\x0134=1\x0152=20260821-00:00:00\x0110=000\x01")
			time.Sleep(time.Second)
			fmt.Fprint(c, "8=FIX.4.4\x0135=W\x0149=SIMULATOR\x0156=NORMALIZER\x0134=2\x0155=DEMO\x01132=100.25\x01133=100.50\x01134=1000\x01135=1200\x0110=000\x01")
			time.Sleep(30 * time.Second)
		}()
	}
}

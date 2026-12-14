package main

import (
	"flag"
	"fmt"
	"net"
	"sync"
)

func main() {
	hostPtr := flag.String("hostname", "localhost", "host to scan")
	maxPort := flag.Int("maxport", 65535, "maximum port number to scan")
	flag.Parse()

	wg := new(sync.WaitGroup)
	for i := 1; i <= *maxPort; i++ {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			address := fmt.Sprintf("%s:%d", *hostPtr, j)
			conn, err := net.Dial("tcp", address)
			if err != nil {
				return
			}
			conn.Close()
			fmt.Printf("%d is open\n", j)
		}(i)
	}
	wg.Wait()
}

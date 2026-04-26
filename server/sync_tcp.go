package server

import (
	"fmt"
	"io"
	"log"
	"net"

	"github.com/theankitbhardwaj/ledis/config"
)

func readCommand(c net.Conn) (string, error) {
	buf := make([]byte, 512)
	n, err := c.Read(buf[:])
	if err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

func respond(cmd string, c net.Conn) error {
	if _, err := fmt.Fprintf(c, "Server: %s\n", cmd); err != nil {
		return err
	}

	return nil
}

func RunSyncTCPServer() {
	log.Printf("Starting ledis server on %s:%d...", config.Host, config.Port)

	connClients := 0

	lsnr, err := net.Listen("tcp", fmt.Sprintf("%v:%v", config.Host, config.Port))
	if err != nil {
		panic(err)
	}

	for {
		c, err := lsnr.Accept()
		if err != nil {
			panic(err)
		}

		connClients++

		log.Printf("New client connected: %s (total clients: %d)", c.RemoteAddr(), connClients)

		for {
			cmd, err := readCommand(c)
			if err != nil {
				err := c.Close()
				connClients--
				log.Printf("Client disconnected: %s (total clients: %d)", c.RemoteAddr(), connClients)
				if err == io.EOF {
					break
				}

				log.Printf("Error reading command from client %s: %v", c.RemoteAddr(), err)
			}

			log.Printf("Received command: %v", cmd)

			if err = respond(cmd, c); err != nil {
				log.Printf("Error responding to client %s: %v", c.RemoteAddr(), err)
			}

		}
	}
}

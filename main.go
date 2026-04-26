package main

import (
	"flag"
	"log"

	"github.com/theankitbhardwaj/ledis/config"
	"github.com/theankitbhardwaj/ledis/server"
)

func setupFlags() {
	flag.StringVar(&config.Host, "h", config.Host, "host for the server")
	flag.IntVar(&config.Port, "p", config.Port, "port to listen on")
	flag.Parse()
}

func main() {
	setupFlags()
	log.Printf("Starting ledis server...")
	server.RunSyncTCPServer()
}

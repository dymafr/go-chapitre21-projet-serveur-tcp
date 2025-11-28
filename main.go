package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {

	cfg, err := LoadConfig("./config.json")
	if err != nil {
		log.Fatalf("Erreur chargement config : %v\n", err)
		return
	}

	InitLogger(cfg.LogFile)
	server, err := NewServer(cfg)
	if err != nil {
		log.Fatalf("Erreur lancement du serveur tcp : %v", err)
		return
	}
	go server.Start()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	<-sigChan

	server.Stop()

}

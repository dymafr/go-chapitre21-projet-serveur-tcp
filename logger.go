package main

import (
	"log"
	"os"
)

var appLogger *log.Logger

func InitLogger(path string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	appLogger = log.New(file, "", log.Ldate|log.Ltime|log.Lshortfile)
	return nil
}

func LogInfo(format string, v ...any) {
	appLogger.Printf("[ INFO ] "+format, v...)
}

func LogError(err error) {
	appLogger.Printf("[ ERROR ] : %s\n", err)
}

func LogConn(addr string) {
	appLogger.Printf("[ CONN ] : nouvelle connexion => %s\n", addr)
}

func LogMsg(addr string, msg string) {
	appLogger.Printf("[ MSG ] : %s : %s\n", addr, msg)
}

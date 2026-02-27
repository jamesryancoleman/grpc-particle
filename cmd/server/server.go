package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/jamesryancoleman/bos/common"
	particle "github.com/jamesryancoleman/particle"
)

const defaultAddr string = "0.0.0.0:50070"

func main() {
	particle.NewServer(defaultAddr)
	common.TermLog.Info("particle driver started", "addr", defaultAddr)
	common.FileLog.Info("particle driver started", "addr", defaultAddr)

	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	common.TermLog.Info("server running, press ctrl+c to exit")
	<-done
	common.TermLog.Info("shutting down")
}

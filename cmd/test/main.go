package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/RainingComputers/deepslate/cmd/test/flows"
	deepslate "github.com/RainingComputers/deepslate/pkg"
	"github.com/google/uuid"
)

func run() error {
	dburl := "postgresql://testing:testing@localhost:5432/testing?sslmode=disable"
	httpAddr := "localhost:8000"
	consoleAddr := "localhost:8001"
	parallelism := 4

	platform, err := deepslate.NewPostgres(1, dburl, httpAddr, 100, 100, 5)
	if err != nil {
		return err
	}

	shutdownCtx, shutdownCancel := context.WithCancel(context.Background())
	defer shutdownCancel()

	deepslate.SpawnInspector(
		platform.(deepslate.PlatformInspector),
		consoleAddr,
		shutdownCtx,
	)

	create, _, _, shutdown, err := deepslate.SpawnWorkers(
		uint(parallelism),
		platform,
		map[string]deepslate.ProgramBlock{
			"even_odd": flows.Counter(),
		},
	)
	if err != nil {
		return err
	}
	defer shutdown()

	id, _, err := create(uuid.Must(uuid.NewV7()).String(), "even_odd")
	if err != nil {
		return err
	}

	log.Printf("created flow %d", id)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	return nil
}

func main() {
	log.Fatalf("%v\n", run())
}

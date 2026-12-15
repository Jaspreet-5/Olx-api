package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Jaspreet-5/go-journey/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {

	cfg := config.MustLoad()

	if len(os.Args) < 2 {
		log.Fatalf("usage: migrate up | down; Entered: %s", os.Args)
	}

	mgr, err := migrate.New("file://migrations", cfg.DatabaseUrl)

	if err != nil {
		log.Fatalf("migrate.new: %v", err)
	}

	defer mgr.Close()

	var command string = os.Args[1]

	switch command {
	case "up":
		fmt.Println("Up called")

		if err := mgr.Up(); err != nil {
			log.Fatalf("mgr.up: %v", err)
		}

	case "down":
		fmt.Println("Down called")

		if err := mgr.Steps(-1); err != nil {
			log.Fatalf("mgr.down: %v", err)
		}

	default:
		log.Fatalf("Unknown command: %s", command)
	}

	fmt.Println("Migration running")
}

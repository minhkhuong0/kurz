package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"forge.nhmk.de/khuong/kurz/internal/db/postgres"
	"forge.nhmk.de/khuong/kurz/internal/handlers"
	"forge.nhmk.de/khuong/kurz/internal/router"
)

var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

func main() {
	const (
		usageVersion = "Print version and exit"
	)
	versionFlag := flag.Bool("version", false, usageVersion)
	versionFlag = flag.Bool("v", false, usageVersion+" (Shorhand)")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("Kurz URL Shortener\nVersion: %s\nCommit: %s\nBuilt :%s\n",
			Version, GitCommit, BuildDate)
		return
	}

	connUrl := os.Getenv("POSTGRESQL_URL")

	repo, err := postgres.NewRepository(connUrl)
	if err != nil {
		log.Fatalf("Can't start database: %v", err)
	}
	defer repo.Close()

	router, err := router.SetupRouter(&handlers.Handler{Repo: repo, DefaultLength: 3, InsertAttempts: 3})
	if err != nil {
		log.Fatalf("Can't setup router: %v", err)
	}
	router.Run(":4392")
}

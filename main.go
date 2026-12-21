package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/swcs/swcs-zerohole/server"
	"github.com/swcs/swcs-zerohole/server/config"
	"github.com/swcs/swcs-zerohole/server/repository"
)

//go:embed all:web/dist
var distFS embed.FS

func main() {
	dist, err := fs.Sub(distFS, "web/dist")
	if err != nil {
		log.Fatal(err)
	}
	cfg := config.Load()
	db, err := repository.Open(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	err = server.New(cfg, dist, db).Listen(":" + cfg.Port)
	db.Close()
	log.Fatal(err)
}

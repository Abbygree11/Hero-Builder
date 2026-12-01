package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Abbygree11/Hero-Builder/internal/compendium"
)

func main() {
	dir := flag.String("dir", "var/compendium", "local immutable snapshot directory")
	verify := flag.Bool("verify", false, "verify existing data without network access")
	flag.Parse()
	if !*verify {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
		defer cancel()
		if err := compendium.Sync(ctx, &http.Client{Timeout: 45 * time.Second}, *dir); err != nil {
			log.Fatal(err)
		}
	}
	catalog, err := compendium.Load(*dir)
	if err != nil {
		log.Fatal(err)
	}
	if err := catalog.ValidateBaseline(); err != nil {
		log.Fatal(err)
	}
	for _, edition := range []string{"2014", "2024"} {
		s, _ := catalog.Summary(edition)
		if err := json.NewEncoder(os.Stdout).Encode(s); err != nil {
			log.Fatal(err)
		}
	}
}

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/it-a-me/wireguard_geolocater/config"
)

func main() {
	flag.Parse()
	for _, arg := range flag.Args() {
		file, err := os.ReadFile(arg)
		if err != nil {
			log.Fatal(err)
		}
		cfg, err := config.Parse(string(file))
		if err != nil {
			log.Fatal(err)
		}
		js, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(string(js))
	}
}

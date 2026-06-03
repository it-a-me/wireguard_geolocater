package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/it-a-me/wireguard_geolocater/config"
	"github.com/it-a-me/wireguard_geolocater/wghttp"
)

type Location struct {
	Config    string
	IP        string
	Country   string
	City      string
	Longitude float32
	Latitude  float32
}

func runConfig(path string, logger *slog.Logger) (Location, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return Location{}, err
	}
	cfg, err := config.Parse(string(file))
	if err != nil {
		return Location{}, err
	}
	peerEndpoints := slices.DeleteFunc(slices.Clone(cfg.Peers),
		func(peer config.PeerConfig) bool {
			return peer.Endpoint == nil
		})
	if len(peerEndpoints) < 1 {
		return Location{}, errors.New("config needs at least one peer with an endpoint")
	}
	client, err := wghttp.HTTPClient(path, logger, cfg.Interface, peerEndpoints[0])
	if err != nil {
		return Location{}, err
	}
	// resp, err := client.Get("https://am.i.mullvad.net/json")
    resp, err := client.Get("https://ipwho.is")
	// resp, err := client.Get("https://protonvpn.com")
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	//    fmt.Print(string(body))
	if err != nil {
		return Location{}, err
	}
	var location Location
	if err := json.Unmarshal(body, &location); err != nil {
		return Location{}, err
	}
	location.Config = path
	return location, nil
}

func main() {
	verbose := flag.Bool("verbose", false, "Enable verbose logging")
	inorder := flag.Bool("inorder", false, "Test vpns one at a time")
	flag.Parse()
	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	wg := sync.WaitGroup{}
	locationChannel := make(chan Location, len(flag.Args()))
	for _, arg := range flag.Args() {
		wg.Go(func() {
			location, err := runConfig(arg, logger)
			if err != nil {
				slog.Error("failed to get ip", "config", arg, "error", err)
				return
			}
			locationChannel <- location
		})
		if *inorder {
			wg.Wait()
			time.Sleep(time.Millisecond * 100)
		}
	}
	wg.Wait()
	close(locationChannel)
	var locations []Location
	for l := range locationChannel {
		locations = append(locations, l)
	}
	body, err := json.Marshal(locations)
	if err != nil {
		slog.Error("failed marshal json", "error", err)
		return
	}
	fmt.Print(string(body))
}

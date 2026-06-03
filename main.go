package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/it-a-me/wireguard_geolocater/config"
	"github.com/it-a-me/wireguard_geolocater/geolocater"
)

func formatName(old string, location geolocator.Location) string {
	name := strings.TrimSuffix(old, ".conf")
	return fmt.Sprintf("%s-%s_%s.conf", name, location.City, location.Country)
}

func runConfig(path string, logger *slog.Logger, copyConfigs bool) (geolocator.Location, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return geolocator.Location{}, err
	}
	cfg, err := config.Parse(string(file))
	if err != nil {
		return geolocator.Location{}, err
	}
	location, err := geolocator.Geolocate(filepath.Base(path), cfg, logger)
	if err != nil {
		return geolocator.Location{}, err
	}
	copyName := formatName(filepath.Base(path), location)
	copyPath, err := filepath.Abs(copyName)
	if err != nil {
		return geolocator.Location{}, err
	}
	if _, err := os.Stat(copyPath); copyConfigs && errors.Is(err, os.ErrNotExist) {
		if err = os.WriteFile(copyPath, file, 0o600); err != nil {
			return geolocator.Location{}, err
		}
		slog.Info("Copied Config", "path", copyPath)
	}
	return location, nil
}

func main() {
	verbose := flag.Bool("verbose", false, "Enable verbose logging")
	inorder := flag.Bool("inorder", false, "Test vpns one at a time")
	copyConfigs := flag.Bool("copy", false, "Copy configs to a name based off their location")
	flag.Parse()
	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	wg := sync.WaitGroup{}
	locationChannel := make(chan geolocator.Location, len(flag.Args()))
	for _, arg := range flag.Args() {
		wg.Go(func() {
			location, err := runConfig(arg, logger, *copyConfigs)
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
	locations := []geolocator.Location{}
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

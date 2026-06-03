package geolocator

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"slices"

	"github.com/it-a-me/wireguard_geolocater/config"
	"github.com/it-a-me/wireguard_geolocater/wghttp"
)

type Location struct {
	Name      string
	IP        string
	Country   string
	City      string
	Longitude float32
	Latitude  float32
}

func Geolocate(name string, cfg config.WireGuardConfig, logger *slog.Logger) (Location, error) {
	peerEndpoints := slices.DeleteFunc(slices.Clone(cfg.Peers),
		func(peer config.PeerConfig) bool {
			return peer.Endpoint == nil
		})
	if len(peerEndpoints) < 1 {
		return Location{}, errors.New("config needs at least one peer with an endpoint")
	}
	client, dev, err := wghttp.HTTPClient(name, logger, cfg.Interface, peerEndpoints[0])
	if err != nil {
		return Location{}, err
	}
	defer dev.Close()
	resp, err := client.Get("https://ipwho.is")
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Location{}, err
	}
	logger.Debug("received response", "body", string(body))
	var location Location

	if err := json.Unmarshal(body, &location); err != nil {
		return Location{}, err
	}
	location.Name = name
	return location, nil
}

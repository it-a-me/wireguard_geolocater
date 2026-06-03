package wghttp

import (
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/it-a-me/wireguard_geolocater/config"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

func HTTPClient(name string, logger *slog.Logger, interfaceCfg config.InterfaceConfig, peerCfg config.PeerConfig) (http.Client, *device.Device, error) {
	var addrs []netip.Addr
	for _, addr := range interfaceCfg.Address {
		addrs = append(addrs, addr.Addr())
	}
	mtu := 1420
	if interfaceCfg.MTU != nil {
		mtu = *interfaceCfg.MTU
	}
	tun, tnet, err := netstack.CreateNetTUN(
		addrs,
		interfaceCfg.DNS,
		mtu)
	if err != nil {
		return http.Client{}, nil, err
	}
	dev := device.NewDevice(tun, conn.NewDefaultBind(), newLogger(name, logger))
	var ipSetCfg strings.Builder
	fmt.Fprintf(&ipSetCfg, `private_key=%s
public_key=%s
endpoint=%s
`,
		hex.EncodeToString(interfaceCfg.PrivateKey),
		hex.EncodeToString(peerCfg.PublicKey),
		(*peerCfg.Endpoint).String())
	for _, allowedIP := range peerCfg.AllowedIPs {
		fmt.Fprintf(&ipSetCfg, "allowed_ip=%s\n", allowedIP.String())
	}
	logger.Debug("IPC set config", "config", name, "ipc", ipSetCfg.String())
	err = dev.IpcSet(ipSetCfg.String())
	if err != nil {
		return http.Client{}, nil, err
	}
	err = dev.Up()
	if err != nil {
		return http.Client{}, nil, err
	}

	client := http.Client{
		Transport: &http.Transport{
			DialContext: tnet.DialContext,
		},
		Timeout: time.Millisecond * 20000,
	}
	return client, dev, nil
}

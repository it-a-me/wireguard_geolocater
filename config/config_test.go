package config_test

import (
	"encoding/base64"
	"net/netip"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/it-a-me/wireguard_geolocater/config"
)

func MustDecodeBase64(src string, t testing.TB) []byte {
	k, err := base64.StdEncoding.DecodeString(src)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestParse(t *testing.T) {
	cases := map[string]config.WireGuardConfig{
		`[Interface]
# Bouncing = 3
# NAT-PMP (Port Forwarding) = off
# VPN Accelerator = on
PrivateKey = ODKFNclB6YROSdpeJk4KdLEwuyFYd8opirbGkGUt6HE=
Address = 10.2.0.2/32
DNS = 10.2.0.1
`: {
			config.InterfaceConfig{
				PrivateKey: MustDecodeBase64("ODKFNclB6YROSdpeJk4KdLEwuyFYd8opirbGkGUt6HE=", t),
				Address:    []netip.Prefix{netip.MustParsePrefix("10.2.0.2/32")},
				DNS:        []netip.Addr{netip.MustParseAddr("10.2.0.1")},
			}, []config.PeerConfig{},
		},
		`[Interface]
# Bouncing = 2
# NAT-PMP (Port Forwarding) = off
# VPN Accelerator = on
PrivateKey = IL5h14uPuNauucVAa2bDhh6mppX+b07F+t2Cc5csCWY=
Address = 10.2.0.2/32, 2a07:b944::2:2/128
DNS = 10.2.0.1, 2a07:b944::2:1
`: {
			Interface: config.InterfaceConfig{
				PrivateKey: MustDecodeBase64("IL5h14uPuNauucVAa2bDhh6mppX+b07F+t2Cc5csCWY=", t),
				Address: []netip.Prefix{
					netip.MustParsePrefix("10.2.0.2/32"),
					netip.MustParsePrefix("2a07:b944::2:2/128"),
				},
				DNS: []netip.Addr{
					netip.MustParseAddr("10.2.0.1"),
					netip.MustParseAddr("2a07:b944::2:1"),
				},
			}, Peers: []config.PeerConfig{},
		},
	}
	for cfg, expected := range cases {
		got, err := config.Parse(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(expected, got, cmpopts.EquateComparable(netip.Addr{}, netip.Prefix{})); diff != "" {
			t.Errorf("Parse(cfg) mismatch (-want +got):\n%s", diff)
		}
	}
}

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
			Interface: config.InterfaceConfig{
				PrivateKey: MustDecodeBase64("ODKFNclB6YROSdpeJk4KdLEwuyFYd8opirbGkGUt6HE=", t),
				Address:    []netip.Prefix{netip.MustParsePrefix("10.2.0.2/32")},
				DNS:        []netip.Addr{netip.MustParseAddr("10.2.0.1")},
			}, Peers: nil,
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
			}, Peers: nil,
		},
		`[Interface]
PrivateKey = cB890ZGe7vx8cKPEPtgyiVarOpz9YPjbz5NghedVq3A=
Address = 10.2.0.2/32, 2a07:b944::2:2/128
DNS = 10.2.0.1, 2a07:b944::2:1
[Peer]
PublicKey = cB890ZGe7vx8cKPEPtgyiVarOpz9YPjbz5NghedVq3A=
PresharedKey = QW9+r9v6wQ/donEIHEU44ble51Wgf2v3XpUSXW8ha/8=
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = 195.242.214.66:51820

# Endpoint = [2a0d:5600:19:31::10]:51820
PersistentKeepalive = 25`: {
			Interface: config.InterfaceConfig{
				PrivateKey: MustDecodeBase64("cB890ZGe7vx8cKPEPtgyiVarOpz9YPjbz5NghedVq3A=", t),
				Address: []netip.Prefix{
					netip.MustParsePrefix("10.2.0.2/32"),
					netip.MustParsePrefix("2a07:b944::2:2/128"),
				},
				DNS: []netip.Addr{
					netip.MustParseAddr("10.2.0.1"),
					netip.MustParseAddr("2a07:b944::2:1"),
				},
			}, Peers: []config.PeerConfig{{
				PublicKey:    MustDecodeBase64("cB890ZGe7vx8cKPEPtgyiVarOpz9YPjbz5NghedVq3A=", t),
				PresharedKey: MustDecodeBase64("QW9+r9v6wQ/donEIHEU44ble51Wgf2v3XpUSXW8ha/8=", t),
				AllowedIPs: []netip.Prefix{
					netip.MustParsePrefix("0.0.0.0/0"),
					netip.MustParsePrefix("::/0"),
				},
				Endpoint: new(netip.MustParseAddrPort("195.242.214.66:51820")),
			}},
		},
		`[Interface]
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
			}, Peers: nil,
		},
		`[Interface]
PrivateKey = IL5h14uPuNauucVAa2bDhh6mppX+b07F+t2Cc5csCWY=
Address = 10.2.0.2/32
Address = 2a07:b944::2:2/128, 2a07:b944::2:3/128
DNS = 10.2.0.1, 10.2.0.3
DNS = 2a07:b944::2:1
`: {
			Interface: config.InterfaceConfig{
				PrivateKey: MustDecodeBase64("IL5h14uPuNauucVAa2bDhh6mppX+b07F+t2Cc5csCWY=", t),
				Address: []netip.Prefix{
					netip.MustParsePrefix("10.2.0.2/32"),
					netip.MustParsePrefix("2a07:b944::2:2/128"),
					netip.MustParsePrefix("2a07:b944::2:3/128"),
				},
				DNS: []netip.Addr{
					netip.MustParseAddr("10.2.0.1"),
					netip.MustParseAddr("10.2.0.3"),
					netip.MustParseAddr("2a07:b944::2:1"),
				},
			}, Peers: nil,
		},
	}
	for cfg, expected := range cases {
		got, err := config.Parse(cfg)
		if err != nil {
			t.Fatal(err)
		}
		comparableTypes := cmpopts.EquateComparable(netip.Addr{}, netip.AddrPort{}, netip.Prefix{})
		if diff := cmp.Diff(expected, got, comparableTypes); diff != "" {
			t.Errorf("Parse(cfg) mismatch (-want +got):\n%s", diff)
		}
	}
}

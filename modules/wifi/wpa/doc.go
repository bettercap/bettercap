// Package wpa implements the client (supplicant) side of the 802.11
// authentication and key handshake protocols - WEP shared-key, WPA/WPA2-PSK
// and WPA3-SAE - purely in Go, on top of raw 802.11 frames.
//
// It is used by the wifi module to perform online bruteforce from a monitor
// mode interface, without requiring a managed interface and wpa_supplicant.
package wpa

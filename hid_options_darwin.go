//go:build darwin

package main

import "github.com/sstallion/go-hid"

func setHIDOpenExclusive(exclusive bool) {
	hid.SetOpenExclusive(exclusive)
}

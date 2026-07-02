//go:build !darwin

package main

import "fmt"

func writeReportsUSBNoClaim(vendorID uint16, productID uint16, reports [][]byte) error {
	return fmt.Errorf("USB no-claim fallback is only implemented on macOS")
}

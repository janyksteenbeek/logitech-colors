//go:build darwin

package main

/*
#cgo darwin pkg-config: libusb-1.0
#include <stdlib.h>
#include <libusb.h>

static int control_transfer(libusb_device_handle *handle, unsigned char *data, int length) {
	return libusb_control_transfer(
		handle,
		0x21,
		0x09,
		0x0200 | data[0],
		1,
		data,
		(unsigned short)length,
		2000
	);
}
*/
import "C"

import (
	"fmt"
	"time"
	"unsafe"
)

func writeReportsUSBNoClaim(vendorID uint16, productID uint16, reports [][]byte) error {
	var ctx *C.libusb_context
	if code := C.libusb_init(&ctx); code != 0 {
		return fmt.Errorf("initialize libusb: %s", libusbError(code))
	}
	defer C.libusb_exit(ctx)

	handle := C.libusb_open_device_with_vid_pid(ctx, C.uint16_t(vendorID), C.uint16_t(productID))
	if handle == nil {
		return fmt.Errorf("open USB device %04x:%04x with libusb: access denied or not found", vendorID, productID)
	}
	defer C.libusb_close(handle)

	for i, report := range reports {
		if len(report) == 0 {
			continue
		}
		code := C.control_transfer(handle, (*C.uchar)(unsafe.Pointer(&report[0])), C.int(len(report)))
		if int(code) != len(report) {
			if code < 0 {
				return fmt.Errorf("libusb control transfer report %d: %s", i+1, libusbError(code))
			}
			return fmt.Errorf("libusb control transfer report %d: wrote %d of %d bytes", i+1, int(code), len(report))
		}
		time.Sleep(time.Millisecond)
	}
	return nil
}

func libusbError(code C.int) string {
	return C.GoString(C.libusb_error_name(code))
}

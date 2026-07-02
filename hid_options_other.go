//go:build !darwin

package main

func setHIDOpenExclusive(exclusive bool) {}

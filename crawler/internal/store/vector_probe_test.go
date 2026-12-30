//go:build !race

package store

func init() { probeVectors = true }

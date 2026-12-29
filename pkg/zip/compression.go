package zip

import (
	"archive/zip"
	"errors"
)

// ErrInvalidCompressionMethod occurs when an invalid compression method is chosen
var ErrInvalidCompressionMethod = errors.New("invalid compression method")

// Deflate algorithm
const Deflate = "deflate"

// Store algorithm
const Store = "store"

// MinCompressionLevel is the lowest supported compression level (no compression)
const MinCompressionLevel = 0

// MaxCompressionLevel is the highest supported compression level (best compression)
const MaxCompressionLevel = 9

// ErrInvalidCompressionLevel occurs when a compression level outside the supported range is chosen
var ErrInvalidCompressionLevel = errors.New("invalid compression level, must be between 0 and 9")

// GetCompressionMethod validates the spec and returns the zip compressor
func GetCompressionMethod(spec string) (uint16, error) {
	switch spec {
	case Deflate:
		return zip.Deflate, nil

	case Store:
		return zip.Store, nil

	default:
		return 0, ErrInvalidCompressionMethod
	}
}

// GetCompressionLevel validates the compression level and returns the flate level to use
func GetCompressionLevel(level int) (int, error) {
	if level < MinCompressionLevel || level > MaxCompressionLevel {
		return 0, ErrInvalidCompressionLevel
	}

	return level, nil
}

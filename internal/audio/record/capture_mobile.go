//go:build ios

package record

import "errors"

// Recording on iOS still needs a native audio session.
func open(device string, push func([]byte)) (capture, error) {
	return nil, errors.New("recording isn't available on this device")
}

// Devices lists no microphones.
func Devices() ([]Device, error) { return nil, nil }

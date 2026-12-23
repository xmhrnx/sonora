//go:build !android && !(ios && arm64) && (!sherpa || windows)

package record

import (
	"context"
	"github.com/mehran9675/sonora/internal/audio/duplex"
)

func OpenDuplex(context.Context, string, *duplex.Stream) (func(), error) { return nil, ErrNoInput }

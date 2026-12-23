package platform

import (
	"context"

	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/audio/record"
)

func RequestMicrophone(_ *giode.App, ctx context.Context) error {
	if err := record.RequestPermission(); err != nil {
		return err
	}
	return ctx.Err()
}

func Microphones() ([]record.Device, error) { return record.Devices() }

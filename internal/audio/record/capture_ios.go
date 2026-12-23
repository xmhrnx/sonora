package record

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework AVFoundation -framework Foundation
#import <AVFoundation/AVFoundation.h>
#import <dispatch/dispatch.h>

// Called on the recorder worker, never the UI thread.
static int request_input(void) {
    @autoreleasepool {
        AVAudioSession *session = [AVAudioSession sharedInstance];
        if (session.recordPermission == AVAudioSessionRecordPermissionUndetermined) {
            dispatch_semaphore_t ready = dispatch_semaphore_create(0);
            [session requestRecordPermission:^(BOOL granted) {
                dispatch_semaphore_signal(ready);
            }];
            dispatch_semaphore_wait(ready, DISPATCH_TIME_FOREVER);
            dispatch_release(ready);
        }
        return session.recordPermission == AVAudioSessionRecordPermissionGranted;
    }
}

// Core Audio capture deactivates the shared session on shutdown. Restore
// playback for the existing audio player before it plays the reply.
static void resume_playback(void) {
    @autoreleasepool {
        AVAudioSession *session = [AVAudioSession sharedInstance];
        [session setCategory:AVAudioSessionCategoryPlayback error:NULL];
        [session setActive:YES error:NULL];
    }
}
*/
import "C"

import (
	"errors"

	"github.com/gen2brain/malgo"
)

// RequestPermission waits for the first microphone permission decision.
func RequestPermission() error {
	if C.request_input() == 0 {
		return errors.New("allow microphone access in iOS Settings to record speech")
	}
	return nil
}

// The selected iOS audio route supplies the device.
func Devices() ([]Device, error)  { return nil, nil }
func backends() [][]malgo.Backend { return [][]malgo.Backend{{malgo.BackendCoreaudio}} }

type iosCapture struct{ capture }

func open(_ string, push func([]byte)) (capture, error) {
	c, err := openInput("", push)
	if err != nil {
		C.resume_playback()
		return nil, err
	}
	return iosCapture{c}, nil
}

func (c iosCapture) stop() {
	c.capture.stop()
	C.resume_playback()
}

func afterDuplex() { C.resume_playback() }

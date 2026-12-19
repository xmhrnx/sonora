package manager

import "runtime"

// mobile is true on Android and iOS, which have no Python runtime.
const mobile = runtime.GOOS == "android" || runtime.GOOS == "ios"

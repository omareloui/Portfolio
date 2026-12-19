package assets

import "time"

// Embedded files have no modtime; ETags drive revalidation instead.
var zeroTime time.Time

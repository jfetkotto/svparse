//go:build race

package driver

// raceDetector is whether the tests run under the race detector, which makes
// them some ten times as slow: those of many designs then try fewer.
const raceDetector = true

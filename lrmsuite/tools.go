//go:build tools

// Package lrmsuite pins the modules whose commands the runner builds.
package lrmsuite

import (
	_ "github.com/jfetkotto/svparse/v2/cmd/svparse"
)

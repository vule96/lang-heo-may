// Package heomay carries the game's pictures, sounds and data files inside the program.
package heomay

import "embed"

//go:embed data assets
var FS embed.FS

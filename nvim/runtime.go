// Package nvim distributes the same Lua frontend used by the installed plugin.
package nvim

import "embed"

//go:embed lua/praxis/*.lua plugin/praxis.lua standalone.lua
var Runtime embed.FS

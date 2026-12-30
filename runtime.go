// Package praxis distributes the same Lua frontend used by the installed plugin.
package praxis

import "embed"

//go:embed lua/praxis/*.lua plugin/praxis.lua doc/praxis.txt standalone.lua
var Runtime embed.FS

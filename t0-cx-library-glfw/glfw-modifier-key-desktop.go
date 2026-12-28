//go:build cxfx && !js

// VIOLATION HOST-023: G, a type of the GLFW library. It moves to cx-host.

package glfw

import (
	goglfw "github.com/go-gl/glfw/v3.3/glfw"
)

// ModifierKey is the ModifierKey of go-gl/glfw.
type ModifierKey = goglfw.ModifierKey

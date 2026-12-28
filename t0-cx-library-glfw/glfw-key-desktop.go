//go:build cxfx && !js

// VIOLATION HOST-022: G, a type of the GLFW library. It moves to cx-host.

package glfw

import (
	goglfw "github.com/go-gl/glfw/v3.3/glfw"
)

// Key is the Key of go-gl/glfw.
type Key = goglfw.Key

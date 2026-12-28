//go:build cxfx && !js

// VIOLATION HOST-020: G, a type of the GLFW library. It moves to cx-host.

package glfw

import (
	goglfw "github.com/go-gl/glfw/v3.3/glfw"
)

// Hint is the Hint of go-gl/glfw.
type Hint = goglfw.Hint

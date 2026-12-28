//go:build cxfx && !js

// VIOLATION HOST-021: G, a type of the GLFW library. It moves to cx-host.

package glfw

import (
	goglfw "github.com/go-gl/glfw/v3.3/glfw"
)

// InputMode is the InputMode of go-gl/glfw.
type InputMode = goglfw.InputMode

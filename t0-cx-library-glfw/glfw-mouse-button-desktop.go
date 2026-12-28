//go:build cxfx && !js

// VIOLATION HOST-025: G, a type of the GLFW library. It moves to cx-host.

package glfw

import (
	goglfw "github.com/go-gl/glfw/v3.3/glfw"
)

// MouseButton is the MouseButton of go-gl/glfw.
type MouseButton = goglfw.MouseButton

//go:build cxfx && !js

// VIOLATION HOST-026: G, a type of the GLFW library. It moves to cx-host.

package glfw

import (
	goglfw "github.com/go-gl/glfw/v3.3/glfw"
)

// Window is the Window of go-gl/glfw.
type Window = goglfw.Window

//go:build cxfx && !js

// VIOLATION HOST-017: G, a type of the GLFW library. It moves to cx-host.

package glfw

import (
	goglfw "github.com/go-gl/glfw/v3.3/glfw"
)

// Action is the Action of go-gl/glfw.
type Action = goglfw.Action

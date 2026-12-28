package main

// hostPackageNames says which names of a Go package reach the host. A nil
// list means every name but those of hostPackageNamesPure.
var hostPackageNames = map[string][]string{
	"C":                              nil,
	"crypto/rand":                    nil,
	"io/ioutil":                      nil,
	"log":                            nil,
	"math/rand":                      nil,
	"math/rand/v2":                   nil,
	"net":                            nil,
	"net/http":                       nil,
	"os":                             nil,
	"os/exec":                        nil,
	"os/signal":                      nil,
	"os/user":                        nil,
	"plugin":                         nil,
	"runtime":                        nil,
	"runtime/debug":                  nil,
	"runtime/pprof":                  nil,
	"syscall":                        nil,
	"syscall/js":                     nil,
	"unsafe":                         nil,
	"golang.org/x/term":              nil,
	"golang.org/x/sys/unix":          nil,
	"golang.org/x/sys/windows":       nil,
	"go.etcd.io/bbolt":               nil,
	"github.com/0magnet/websh/shell": nil,
	"github.com/go-gl/gl/v3.2-compatibility/gl": nil,
	"github.com/go-gl/glfw/v3.3/glfw":           nil,
	"github.com/skycoin/gltext":                 nil,
	"golang.org/x/mobile/exp/audio/al":          nil,
	"path/filepath":                             {"Abs", "EvalSymlinks", "Glob", "Walk", "WalkDir"},
	// Parse and the decoders of a Time compare the offset with the time zone of
	// the host.
	"time": {"After", "AfterFunc", "Local", "NewTicker", "NewTimer", "Now", "Parse", "Since", "Sleep", "Tick", "Ticker", "Timer", "Until"},
	// The functions whose last bits differ by processor and C library.
	"math": {"Acos", "Acosh", "Asin", "Asinh", "Atan", "Atan2", "Atanh", "Cbrt", "Cos", "Cosh", "Erf", "Erfc", "Erfcinv", "Erfinv", "Exp", "Exp2", "Expm1", "Gamma", "Hypot", "J0", "J1", "Jn", "Lgamma", "Log", "Log10", "Log1p", "Log2", "Pow", "Sin", "Sincos", "Sinh", "Tan", "Tanh", "Y0", "Y1", "Yn"},
}

// hostPackageNamesPure are names of the packages above that reach no host.
var hostPackageNamesPure = map[string]bool{
	// Views of the memory of CX itself.
	"unsafe.Slice":      true,
	"unsafe.SliceData":  true,
	"unsafe.String":     true,
	"unsafe.StringData": true,
	"unsafe.Alignof":    true,
	"unsafe.Offsetof":   true,
	"unsafe.Sizeof":     true,
}

// hostPackagesOwn are the packages of this repository that hold files,
// sockets, the terminal, traces and profiles. Core, compiler and runtime
// packages name none of them.
var hostPackagesOwn = map[string]bool{
	"t0-cx-core-hostcommand":                    true,
	"t0-cx-core-terminal":                       true,
	"t0-cx-library-driver/t0-cx-core-filetable": true,
	"t0-cx-library-driver/t1-cx-core-sandbox":   true,
	"t0-cx-runtime-filelog":                     true,
	"t1-cx-core-hosttrace":                      true,
	"t1-cx-core-networkbatch":                   true,
	"t1-cx-runtime-profiling":                   true,
	"t2-cx-core-fileprovider":                   true,
}

// hostHeadersPure are the C headers that reach no host.
var hostHeadersPure = map[string]bool{
	"errno.h":     true,
	"math.h":      true,
	"stdatomic.h": true,
	"stdint.h":    true,
	"stdlib.h":    true,
	"string.h":    true,
}

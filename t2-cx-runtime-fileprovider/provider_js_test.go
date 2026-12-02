//go:build js

package fileprovider

import (
	"syscall/js"
	"testing"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-hostcommand"
	sandbox "github.com/skycoin/skycoin-cx/t1-cx-runtime-sandbox"
)

// fileLocalStorageShim is a localStorage for Node, which has none without
// --localstorage-file.
const fileLocalStorageShim = `globalThis.localStorage = (() => {
	const items = new Map();
	return {
		get length() { return items.size; },
		key(index) { const keys = Array.from(items.keys()); return index < keys.length ? keys[index] : null; },
		getItem(key) { return items.has(key) ? items.get(key) : null; },
		setItem(key, value) { items.set(key, String(value)); },
		removeItem(key) { items.delete(key); },
	};
})();`

func fileProviderLocalStorageOpen(t *testing.T) *FileSystemProvider {
	t.Helper()
	fileSystem, fileError := sandbox.FileSystemOpen(sandbox.FileSystemBackingLocalStorage, "")
	if fileError != nil {
		t.Fatal(fileError.FileErrorTextOf(nil))
	}
	return FileSystemProviderMake(fileSystem)
}

// The localstorage backing gives the results of the ram disk, its file
// commands are host state, and its files outlive the backing.
func TestFileSystemProviderLocalStorage(t *testing.T) {
	if js.Global().Get("localStorage").IsUndefined() {
		js.Global().Call("eval", fileLocalStorageShim)
	}
	provider := fileProviderLocalStorageOpen(t)
	want := fileScriptTranscript(fileScriptRun(t, FileSystemProviderMake(sandbox.FileSystemMemoryMake())))
	if got := fileScriptTranscript(fileScriptRun(t, provider)); got != want {
		t.Errorf("localstorage gave\n%s\nram disk gave\n%s", got, want)
	}
	if name := provider.ProviderName(); name != "localstorage" {
		t.Errorf("provider name %q", name)
	}
	if class := provider.ProviderCommandClass(hostcommand.CommandKindFileRead); class != hostcommand.CommandClassHostState {
		t.Errorf("a file read on localstorage is %s", hostcommand.CommandClassName(class))
	}
	var result hostcommand.CommandResult
	command := hostcommand.CommandFileOpenMake([]byte("kept"), hostcommand.CommandFileOpenModeCreate)
	provider.ProviderCommandRun(&command, &result)
	resource := result.CommandResultResource
	command = hostcommand.CommandFileWriteMake(resource, []byte("outlives"))
	provider.ProviderCommandRun(&command, &result)
	command = hostcommand.CommandFileCloseMake(resource)
	provider.ProviderCommandRun(&command, &result)
	command = hostcommand.CommandFileReadWholeMake([]byte("kept"))
	fileProviderLocalStorageOpen(t).ProviderCommandRun(&command, &result)
	if result.CommandResultCode != 0 || string(result.CommandResultBytes) != "outlives" {
		t.Errorf("a new localstorage backing reads code %d %q", result.CommandResultCode, result.CommandResultBytes)
	}
}

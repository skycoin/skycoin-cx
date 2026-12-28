package main

// objmodelgenRunTemplates holds the gid, mng and test templates of the run
// objects. A bad Gid comes from a CX program, so nothing here asserts, and
// nothing imports fmt, which is too large for cx-core-image.
const objmodelgenRunTemplates = `
{{- define "gid" -}}
package {{.ObjectPackage}}

import "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"

// {{.ObjectTypeName}}Gid names one {{.ObjectTypeName}} of a run, see docs/RunState.md.
type {{.ObjectTypeName}}Gid int64

const (
	{{.ObjectTypeName}}GidTypeTag uint8 = gidtag.{{.ObjectTypeName}}
	{{.ObjectTypeName}}GidNil {{.ObjectTypeName}}Gid = 0
)
{{end}}

{{- define "mng" -}}
package {{.ObjectPackage}}

import "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"

// {{.ObjectTypeName}}MngCap is the most live {{.ObjectTypeName}} objects of a run.
const {{.ObjectTypeName}}MngCap = {{.ObjectCapacity}}

// {{.ObjectTypeName}}Mng is the only place a {{.ObjectTypeName}} of a run is allocated and
// released, see docs/RunState.md. Its zero value is empty and ready.
type {{.ObjectTypeName}}Mng struct {
	{{.ObjectTypeName}}MngObjects [{{.ObjectTypeName}}MngCap]{{.ObjectTypeName}}
	{{.ObjectTypeName}}MngGenerations [{{.ObjectTypeName}}MngCap]uint32 // generation of each slot, 0 while never used
	{{.ObjectTypeName}}MngLive [{{.ObjectTypeName}}MngCap]bool // slot holds a live object
	{{.ObjectTypeName}}MngLen int // live objects
}

// {{.ObjectTypeName}}Alloc returns the Gid of a new zero {{.ObjectTypeName}} in the lowest free
// slot, or {{.ObjectTypeName}}GidNil when there is none.
func (manager *{{.ObjectTypeName}}Mng) {{.ObjectTypeName}}Alloc() {{.ObjectTypeName}}Gid {
	for index := range manager.{{.ObjectTypeName}}MngObjects {
		if manager.{{.ObjectTypeName}}MngLive[index] || manager.{{.ObjectTypeName}}MngGenerations[index] == gidtag.GidGenerationLast {
			continue
		}
		if manager.{{.ObjectTypeName}}MngGenerations[index] == 0 {
			manager.{{.ObjectTypeName}}MngGenerations[index] = gidtag.GidGenerationFirst
		}
		manager.{{.ObjectTypeName}}MngObjects[index] = {{.ObjectTypeName}}{}
		manager.{{.ObjectTypeName}}MngLive[index] = true
		manager.{{.ObjectTypeName}}MngLen++
		return {{.ObjectTypeName}}Gid(gidtag.GidOfSlot({{.ObjectTypeName}}GidTypeTag, manager.{{.ObjectTypeName}}MngGenerations[index], uint32(index)))
	}
	return {{.ObjectTypeName}}GidNil
}

// {{.ObjectTypeName}}Get returns a borrowed pointer to the object, or nil when gid names
// no live object, which {{.ObjectTypeName}}GidFault explains. Do not keep it over a call.
func (manager *{{.ObjectTypeName}}Mng) {{.ObjectTypeName}}Get(gid {{.ObjectTypeName}}Gid) *{{.ObjectTypeName}} {
	index := gidtag.GidSlotIndex(int64(gid))
	if gidtag.GidTag(int64(gid)) != {{.ObjectTypeName}}GidTypeTag || index >= {{.ObjectTypeName}}MngCap ||
		!manager.{{.ObjectTypeName}}MngLive[index] || manager.{{.ObjectTypeName}}MngGenerations[index] != gidtag.GidSlotGeneration(int64(gid)) {
		return nil
	}
	return &manager.{{.ObjectTypeName}}MngObjects[index]
}

// {{.ObjectTypeName}}Release frees the object, and raises the generation of its slot so
// gid names nothing. It reports false when gid names no live object.
func (manager *{{.ObjectTypeName}}Mng) {{.ObjectTypeName}}Release(gid {{.ObjectTypeName}}Gid) bool {
	object := manager.{{.ObjectTypeName}}Get(gid)
	if object == nil {
		return false
	}
	*object = {{.ObjectTypeName}}{}
	index := gidtag.GidSlotIndex(int64(gid))
	manager.{{.ObjectTypeName}}MngLive[index] = false
	manager.{{.ObjectTypeName}}MngGenerations[index]++
	manager.{{.ObjectTypeName}}MngLen--
	return true
}

// {{.ObjectTypeName}}GidFault says why gid names no live object.
func (manager *{{.ObjectTypeName}}Mng) {{.ObjectTypeName}}GidFault(gid {{.ObjectTypeName}}Gid) gidtag.GidFault {
	return gidtag.GidFaultOf(int64(gid), {{.ObjectTypeName}}GidTypeTag, manager.{{.ObjectTypeName}}MngLive[:], manager.{{.ObjectTypeName}}MngGenerations[:])
}

// {{.ObjectTypeName}}GidOfIndex returns the Gid of the live object in slot index, for an
// opcode whose handle is the bare slot number, or {{.ObjectTypeName}}GidNil.
func (manager *{{.ObjectTypeName}}Mng) {{.ObjectTypeName}}GidOfIndex(index int32) {{.ObjectTypeName}}Gid {
	if uint32(index) >= {{.ObjectTypeName}}MngCap || !manager.{{.ObjectTypeName}}MngLive[index] {
		return {{.ObjectTypeName}}GidNil
	}
	return {{.ObjectTypeName}}Gid(gidtag.GidOfSlot({{.ObjectTypeName}}GidTypeTag, manager.{{.ObjectTypeName}}MngGenerations[index], uint32(index)))
}

// {{.ObjectTypeName}}Len is the number of live objects.
func (manager *{{.ObjectTypeName}}Mng) {{.ObjectTypeName}}Len() int {
	return manager.{{.ObjectTypeName}}MngLen
}
{{end}}

{{- define "test" -}}
package {{.ObjectPackage}}

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

func TestFunctional{{.ObjectTypeName}}Mng(t *testing.T) {
	manager := &{{.ObjectTypeName}}Mng{}
	var gids [{{.ObjectTypeName}}MngCap]{{.ObjectTypeName}}Gid
	for index := range gids {
		gids[index] = manager.{{.ObjectTypeName}}Alloc()
		if manager.{{.ObjectTypeName}}Get(gids[index]) == nil || manager.{{.ObjectTypeName}}GidOfIndex(int32(index)) != gids[index] {
			t.Fatalf("slot %d is not live after its Alloc", index)
		}
	}
	if gid := manager.{{.ObjectTypeName}}Alloc(); gid != {{.ObjectTypeName}}GidNil || manager.{{.ObjectTypeName}}Len() != {{.ObjectTypeName}}MngCap {
		t.Fatalf("Alloc of a full manager gives %#x, Len %d", int64(gid), manager.{{.ObjectTypeName}}Len())
	}
	if !manager.{{.ObjectTypeName}}Release(gids[0]) || manager.{{.ObjectTypeName}}Release(gids[0]) || manager.{{.ObjectTypeName}}GidOfIndex(0) != {{.ObjectTypeName}}GidNil {
		t.Fatal("a release frees a slot once")
	}
	if manager.{{.ObjectTypeName}}Alloc() == gids[0] {
		t.Fatal("a reused slot gives the old Gid")
	}
	for want, gid := range map[string]{{.ObjectTypeName}}Gid{
		"is too old": gids[0],
		"names no {{.ObjectTypeName}}": {{.ObjectTypeName}}GidNil,
		"of type": {{.ObjectTypeName}}Gid(gidtag.GidOfSlot({{.ObjectTypeName}}GidTypeTag+1, 1, 0)),
		"has no slot": {{.ObjectTypeName}}Gid(gidtag.GidOfSlot({{.ObjectTypeName}}GidTypeTag, 1, {{.ObjectTypeName}}MngCap)),
	} {
		if text := manager.{{.ObjectTypeName}}GidFault(gid).Error(); manager.{{.ObjectTypeName}}Get(gid) != nil || !strings.Contains(text, want) || !strings.Contains(text, "{{.ObjectTypeName}}") {
			t.Errorf("the fault of %#x is %q, want %q", int64(gid), text, want)
		}
	}
	if manager.{{.ObjectTypeName}}GidOfIndex(-1) != {{.ObjectTypeName}}GidNil || manager.{{.ObjectTypeName}}GidOfIndex({{.ObjectTypeName}}MngCap) != {{.ObjectTypeName}}GidNil {
		t.Error("an index outside the slots has a Gid")
	}
	// A slot at the last generation is never used again.
	manager = &{{.ObjectTypeName}}Mng{}
	manager.{{.ObjectTypeName}}MngGenerations[0] = gidtag.GidGenerationLast
	if gid := manager.{{.ObjectTypeName}}Alloc(); gidtag.GidSlotIndex(int64(gid)) == 0 {
		t.Error("Alloc reuses a slot of the last generation")
	}
}
{{end}}
`

# Runtime modules

A design for CX programs made of modules that can be changed, recompiled,
unloaded and reloaded while the program runs, without losing their objects.
Nothing here is built yet. Requested in
[#782](https://github.com/skycoin/skycoin-cx/issues/782).

## Contents

* [Goals](#goals)
* [Modules and layers](#modules-and-layers)
* [Versions](#versions)
* [State, managers and objects](#state-managers-and-objects)
* [Layer 1](#layer-1)
* [Changing a module](#changing-a-module)
* [How the runtime swaps code](#how-the-runtime-swaps-code)
* [Example: Tetris](#example-tetris)
* [Worked example: a change at run time](#worked-example-a-change-at-run-time)
* [Failure cases](#failure-cases)
* [Backends](#backends)
* [What exists and what to build](#what-exists-and-what-to-build)

## Goals

1. A program is a set of modules. Each module can be replaced while the
   program runs.
2. A replaced module keeps its data. Objects are saved before the unload
   and loaded back after the reload.
3. Calls inside a module stay as fast as today. Only calls between modules
   pay one extra indexed load.
4. The order of every unload and reload follows from the import graph, so
   no module ever runs against a dependency that is gone.

## Modules and layers

A module is the unit that is compiled, loaded and unloaded. It is one CX
package, or a folder of them that always change together.

Each module has:

| Field | Meaning |
| --- | --- |
| id | a number the registry gives at first load, unique, never reused |
| name | the package path, such as `tetris/board` |
| layer | 1 to N |
| version | `v_xxx_yyy`, see [Versions](#versions) |
| imports | the modules it imports, each at a lower layer |
| exports | the functions and types other modules may use |

The layer rule: **a module imports only from layers below its own.** A
module at layer 3 may import layer 2 and layer 1, never layer 3 or 4.

The rule is strict (not "same layer or lower") on purpose. It makes the
import graph acyclic by construction, and it makes every unload and reload
order a sort by layer, with no graph search.

When a lower module must call into a higher one, such as a main loop that
calls the renderer, the higher module registers a function with the lower
one at load time, and the lower one calls it through that registration
(see the [Tetris](#example-tetris) hooks). The import still points down.

## Versions

Each module carries two counters, written `v_xxx_yyy`.

* `xxx`, the code counter, goes up by one when the module's own source
  changes and it is recompiled.
* `yyy`, the upstream counter, goes up by one when the module is reloaded
  only because a module it imports, directly or through others, was
  reloaded. Its own source did not change.

So `v_004_002` reads: the fourth version of this module's own code, and
the second reload of that code caused by changes below it. The pair tells
apart "this module changed" and "something this module depends on
changed", which is what a debugger, a cache or a log needs to know.

The registry also keeps a load generation per module, a single number that
goes up on every reload for any reason. The runtime uses it to catch a
stale import, see [How the runtime swaps code](#how-the-runtime-swaps-code).

## State, managers and objects

Each module's data lives in one place, so it can be saved and loaded as a
whole. This follows the object model the CX compiler already uses for its
own IR ([ObjectModel.md](ObjectModel.md)): a definition, a manager that
owns every object of a type, a generational index that names one object,
and one state struct that owns every manager.

For a module:

* **State.** One struct per module, `<Module>State`, holding the module's
  managers and nothing else. It is the module's only global.
* **Manager.** `<Obj>Mng` owns every object of one type in an array of
  slots. It has `Alloc` (take a slot, return its Gid), `Get` (Gid to the
  object), `Release` (return the slot to the pool), `Len` and `Cap`. This
  is the object pool: get, return, delete.
* **Gid.** An `i64` that names one object: slot index, generation and type
  tag ([ObjectModel.md, Gid](ObjectModel.md#gid-the-generational-index)).

The rules:

1. No object exists outside a manager's slots. There are no loose heap
   objects in a module.
2. An object refers to another object by Gid, never by pointer. This holds
   inside a module and across modules.
3. Only the module that owns a manager calls its `Alloc` and `Release`.
   Other modules use the owner's exported functions.

Rule 2 is what makes reload cheap. A save writes each manager slot for
slot, and a load reads it back into the same slots, so every Gid held
anywhere, in this module or another, still names the same object after the
reload. Nothing is fixed up.

### Save and load

```
<Module>StateSave(state) -> []ui8
    for each manager in a fixed order:
        <Obj>MngSave(manager) -> []ui8
<Module>StateLoad(state, []ui8)
    for each manager in the same order:
        <Obj>MngLoad(manager, []ui8)
```

A manager writes a header and then its slots:

| Field | Size | Meaning |
| --- | --- | --- |
| type tag | 1 | the Gid tag of the object type |
| layout hash | 8 | hash of the object's field names, types and order |
| cap, len | 4 + 4 | the slot counts |
| generations | 4 per slot | so released slots keep their generation |
| objects | per slot | each object encoded with `serialize.CxSerializeValueEncode`, which exists today |

The layout hash tells a load whether the object type changed. If it is the
same, the bytes are read as they are. If it differs, the new module must
provide a migration function for that type, `<Obj>Migrate(oldBytes,
oldLayoutHash) -> new object`, or the reload is refused before anything is
unloaded (see [Failure cases](#failure-cases)).

## Layer 1

Layer 1 holds the system modules every program gets. They are loaded first
and never reloaded while the program runs.

| Module | Holds |
| --- | --- |
| `module/registry` | every module: id, name, layer, version, generation, imports, exports. The import graph and the dependents of each module. |
| `module/loader` | compile, load and unload. Fills and swaps import tables. |
| `module/store` | a manager of saved state: one `[]ui8` per module id, kept across that module's unload and reload |
| `module/hooks` | the registration tables that let lower layers call higher ones (see the Tetris main loop) |

A program asks layer 1 to change a module with one call:

```
module.Reload(name) -> error
```

## Changing a module

`module.Reload("tetris/board")` runs these steps in order. Steps 1 and 2
can fail without changing anything.

1. **Change.** The new source is in place.
2. **Recompile.** Compile the module, and every module that imports it,
   directly or through others, against the new exports. Check every saved
   object layout has the same hash or a migration function. If anything
   fails, stop here: the running program is untouched.
3. **Version.** The changed module gets `xxx + 1`. Every dependent gets
   `yyy + 1`. Every reloaded module gets generation + 1.
4. **Wait for a safe point.** The swap runs only when no CX stack frame
   belongs to a module about to unload. In a program with a main loop that
   is the point between two loop iterations.
5. **Save.** For each module to reload, call its `StateSave` and put the
   bytes in `module/store`.
6. **Unload, leaf first.** Unload the dependents from the highest layer
   down, then the changed module. A module's hooks are removed from
   `module/hooks` when it unloads.
7. **Load, root first.** Load the changed module, then its dependents from
   the lowest layer up. Each one's import table is filled from the new
   export tables.
8. **Restore.** For each reloaded module, call its `StateLoad` with the
   bytes from `module/store` (migrating where the layout changed), then its
   load function, which registers its hooks again.
9. **Free.** The old code of each module is freed when no frame refers to
   it, which after step 4 is at once.

## How the runtime swaps code

This is the mechanism under steps 6 to 9. It was posted to the dev group
on 2026-12-06.

* Built-in opcodes and library functions keep their fixed global numbers.
  User code cannot add to that set, so it never changes on reload.
* Each module has its own code segment and data segment. Calls inside a
  module use the module's local function index. Globals use an offset from
  the module's data base. Both are fixed at compile time and as fast as
  today.
* A call into another module goes through the caller's import table, the
  CX form of an ELF GOT. The loader fills each entry by looking the name
  up in the export table of the module that defines it. A cross module
  call is one indexed load and an indirect call.
* Each import table entry carries the generation of the module it points
  at. A call that finds a generation older than the registry's is a stale
  entry, which is a loader bug, and fails with an assert instead of
  running freed code.
* The old code of a module is freed only when no frame on any CX stack
  belongs to it. The CX runtime owns the stacks, so it can check this.

## Example: Tetris

Four layers.

| Layer | Module | Holds | Imports |
| --- | --- | --- | --- |
| 1 | `module/registry`, `module/loader`, `module/store`, `module/hooks` | the system modules | none |
| 2 | `tetris/loop` | the main loop: frame timer, tick, calls the hooks for update, input and draw | `module/hooks` |
| 3 | `tetris/board` | the board grid, the falling piece, score and level | `tetris/loop` (for the tick rate) |
| 3 | `tetris/pieces` | the seven piece shapes and their rotations | none above layer 1 |
| 4 | `tetris/input` | keys to moves | `tetris/board` |
| 4 | `tetris/render` | draws the board, the piece and the score | `tetris/board`, `tetris/pieces` |

`tetris/loop` is at layer 2 and cannot import `render` at layer 4. Instead
each higher module registers its function when it loads:

```
// tetris/render, layer 4
func RenderModuleLoad() {
    hooks.HookAdd("frame.draw", RenderFrameDraw)
}

// tetris/loop, layer 2
func LoopFrame() {
    hooks.HookCall("frame.input")
    hooks.HookCall("frame.update")
    hooks.HookCall("frame.draw")
}
```

The state of `tetris/board`:

```
type BoardCell struct { color i32 }
type BoardPiece struct { shape i32; rotation i32; x i32; y i32 }

type BoardState struct {
    CellMng  BoardCellMng   // width * height cells
    PieceMng BoardPieceMng  // the falling piece and the next one
    score    i64
    level    i32
}
```

Every cell and piece is a slot in its manager. The renderer holds the Gid
of the falling piece and reads it with `board.BoardPieceGet(gid)`.

## Worked example: a change at run time

The game is running. Versions before:

| Module | Version |
| --- | --- |
| `tetris/loop` | v_001_000 |
| `tetris/board` | v_001_000 |
| `tetris/pieces` | v_001_000 |
| `tetris/input` | v_001_001 |
| `tetris/render` | v_002_000 |

### Change 1: new colors in the renderer (a leaf)

`tetris/render` is edited and `module.Reload("tetris/render")` runs.

1. Recompile `render`. Nothing imports it, so nothing else compiles.
2. `render` goes to v_003_000.
3. At the end of the current frame: save `render`'s state (it has none),
   remove its `frame.draw` hook, unload it, load the new code, run its load
   function, which adds the hook again.
4. The next frame draws with the new colors. The board, the falling piece
   and the score are untouched, because `board` did not reload.

### Change 2: a wider board, a new field in BoardPiece

`tetris/board` is edited: the board becomes 12 cells wide, and
`BoardPiece` gets a new field `hold i32`.

1. Recompile `board`, then its dependents `input` and `render`, against
   the new exports. `BoardPiece`'s layout hash changed, so the new `board`
   must export `BoardPieceMigrate`. It does: it copies the four old fields
   and sets `hold` to 0. `BoardCell` did not change, but the cell count
   did, so `BoardStateMigrate` copies the 10 old columns into the 12 new
   ones and fills the new columns empty.
2. Versions: `board` v_002_000, `input` v_001_002, `render` v_003_001.
3. At the end of the frame, save `board`, `input` and `render` into
   `module/store`.
4. Unload leaf first: `render` and `input` (layer 4), then `board`
   (layer 3).
5. Load root first: `board`, then `input` and `render`.
6. Restore: `board` loads its bytes through the migration functions.
   `input` and `render` load theirs as they were. Hooks are added again.
7. The next frame runs on a 12 wide board with the same pieces, score and
   level. The renderer's Gid of the falling piece still names the same
   slot.

`tetris/loop` and `tetris/pieces` never unloaded.

## Failure cases

| Case | Result |
| --- | --- |
| The new source does not compile | refused at step 2, nothing changed |
| A dependent does not compile against the new exports | refused at step 2, nothing changed |
| An object layout changed and there is no migration function | refused at step 2, nothing changed |
| A frame of a module to unload never leaves the stack (a module stuck in a loop) | the reload waits at step 4. A timeout refuses it, nothing changed |
| A migration function fails during restore | the new code is loaded but its state is not. The old bytes stay in `module/store`, so the reload can be undone by reloading the previous source |
| A module imports from its own layer or higher | refused at compile time |

## Backends

* **VM.** The first target. The VM owns the stacks and the code segments,
  so it can do every step above.
* **LLVM native.** Each module compiles to a position independent shared
  object, loaded with `dlopen`. The import table is the GOT the linker
  already makes.
* **wasm.** Wasm has no `dlopen`. Each module is a separate instance,
  linked through imports and exports and a shared function table called
  with `call_indirect`. The table plays the import table's role.

## What exists and what to build

Exists today:

* The object model of Def, Mng, Gid and one state struct, used for the
  compiler IR ([ObjectModel.md](ObjectModel.md)) and its generated
  managers.
* `serialize.CxSerializeValueEncode` and `CxSerializeValueDecode`, which
  encode a value from the reflect type table ([LanguageGuide.md](../LanguageGuide.md)).
* The package loader and the package graph tools
  (`t1-cx-compiler-packageloader`, `t2-cx-tools-packagegraph`).

To build, in order:

1. Managers for CX programs: generate `<Obj>Mng` with `Alloc`, `Get`,
   `Release`, `Save` and `Load` for a user struct, as the compiler does for
   its own IR. Useful on its own, before any reload.
2. The layer rule and the module table in the compiler: a layer per
   module, refuse an import that is not lower.
3. Per module code and data segments and import tables in the VM.
4. The layer 1 modules and `module.Reload`, on the VM.
5. Tetris as the test program, with a test for each failure case.
6. LLVM and wasm backends.

The agent side, a cx-agent that writes, runs and changes a plugin in its
sandbox, is
[skycoin-cx-agents#68](https://github.com/skycoin/skycoin-cx-agents/issues/68).

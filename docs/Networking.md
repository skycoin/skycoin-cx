# Networking

`sys/net` is the system library `net`, number 2, so a program imports it and
the run enables it.

```
cx --enable=net program.cx
```

A program never reads a socket. The runtime reads every socket in the
background and buffers what arrives. The program calls `net.Update`, which
makes everything that arrived since the last update one fixed batch, and then
reads the entries of the batch. Nothing the program can see changes between
two updates. See [skycoin-cx#508](https://github.com/skycoin/skycoin-cx/issues/508)
and the System libraries section of [LanguageGuide.md](../LanguageGuide.md#the-net-library).

## Functions

Every function is its own opcode, 805 to 819, 1043 and 1044, in the group `OpcodeGroupNet`
(decision D119), `constants.OpcodeNetUpdate` to
`constants.OpcodeNetUDPPeerResolve`. Until 2611250004 they were functions
5 to 19 of library 2, called through `LibraryCall` (795), and those numbers
are deprecated, reassignable from 2711250001. Functions 1 to 4, the
blocking `tcp.Dial`, `tcp.Listen`, `tcp.Accept` and `tcp.Close`, are
deprecated since 2611240004 and reassignable from 2711240001.

| Number | Function | Does |
| --- | --- | --- |
| 805 | `net.Update(waitMilliseconds i32) (count i32)` | makes the new batch and returns its entry count. When nothing has arrived it waits up to `waitMilliseconds` for something to arrive, 0 does not wait |
| 806 | `net.ReadyCount() (count i32)` | the entries of the batch `net.ReadyNext` has not returned yet |
| 807 | `net.ReadyNext() (handle i32, trigger i32, messageId i32, detail i32)` | the next entry, or `net.TriggerNone` after the last |
| 808 | `net.Clock() (milliseconds i64)` | the clock reading of the last update, milliseconds since the run started |
| 809 | `net.Read(handle i32, messageId i32, buffer [N]ui8, offset i32) (length i32)` | copies the payload of a data entry from byte `offset` on into `buffer` and returns the bytes copied |
| 810 | `net.Write(handle i32, buffer [N]ui8, length i32) (queued i32)` | queues the first `length` bytes of `buffer` for the next update and returns the bytes queued |
| 811 | `net.Close(handle i32) (closed bool)` | closes and frees the handle. What was written since the last update is still sent |
| 812 | `net.TimeoutSet(handle i32, milliseconds i32) (set bool)` | starts a timeout on the handle, 0 stops it |
| 813 | `net.TCPListen(host str, port i32) (handle i32)` | opens a TCP listener. Port 0 takes a free port |
| 814 | `net.TCPDial(host str, port i32) (handle i32)` | starts a TCP connection |
| 815 | `net.UDPListen(host str, port i32) (handle i32)` | opens a UDP socket bound to the address |
| 816 | `net.UDPDial(host str, port i32) (handle i32)` | opens a UDP socket whose `net.Write` goes to the address |
| 817 | `net.UDPReadFrom(handle i32, messageId i32, buffer [N]ui8, offset i32) (length i32, peer i32)` | `net.Read` for UDP, and the peer the datagram came from |
| 818 | `net.UDPWriteTo(handle i32, peer i32, buffer [N]ui8, length i32) (queued i32)` | queues one datagram to the peer, and returns its length or 0 when it does not fit |
| 819 | `net.UDPPeerResolve(host str, port i32) (peer i32)` | the peer of a numeric address, added to the peer table |
| 1043 | `net.WriteWaitSet(handle i32, wait bool) (set bool)` | with `false`, a TCP peer that stops reading holds up no other socket, see [Slow peers](#slow-peers). Call it before the first write |
| 1044 | `net.ReadPauseSet(handle i32, paused bool) (set bool)` | stops or resumes the reads of a TCP connection |

Decision D19 asked for `tcp.Read`, `tcp.Write` and the UDP functions
`Listen`, `Dial`, `ReadFrom`, `WriteTo` and `Close`. They are `net.Read` and
`net.Write` on a TCP handle, and `net.UDPListen`, `net.UDPDial`,
`net.UDPReadFrom`, `net.UDPWriteTo` and `net.Close`, tested by
`tests/integration/test-net-tcp.cx` and `tests/integration/test-net-udp.cx` with their replay
records. The file functions of D19 are `os.OpenReadWrite`, `os.Sync` and
`os.Remove` of the file library.

A function that opens a socket returns its handle at once, or 0 when the
handle table is full. Its result is an entry of a later update: listening,
connected or error. A function given a handle that is not open returns 0 or
false. A buffer is a `ui8` array of any length or a `[]ui8` slice, a global
or a local, read or filled in place. A slice runs on the old loop. Any other
buffer is a runtime error on the old loop and does
not lower on vm.

## Entries

An entry is a socket handle, a trigger, a message id and a detail. The
message id is the index of the entry in the batch, which `net.Read` takes.

| Trigger | Value | Detail |
| --- | --- | --- |
| `net.TriggerNone` | 0 | after the last entry |
| `net.TriggerData` | 1 | the payload length |
| `net.TriggerAccepted` | 2 | the handle of the connection the listener accepted |
| `net.TriggerConnected` | 3 | 0. A TCP dial connected, or a UDP dial is ready |
| `net.TriggerListening` | 4 | the port the listener is bound to |
| `net.TriggerClosed` | 5 | 0. The peer closed the TCP connection |
| `net.TriggerError` | 6 | the error, below |
| `net.TriggerTimeout` | 7 | 0. A timeout `net.TimeoutSet` started expired |
| `net.TriggerDropped` | 8 | the UDP datagrams dropped since the last dropped entry of the socket |
| `net.TriggerSent` | 9 | 0. The peer took the block before, for a socket set with `net.WriteWaitSet` |

| Error | Value |
| --- | --- |
| `net.ErrorOther` | 1 |
| `net.ErrorRefused` | 2 |
| `net.ErrorReset` | 3 |
| `net.ErrorTimeout` | 4, a TCP dial that did not connect in 30 seconds |
| `net.ErrorAddress` | 5, an address that does not parse or resolve |
| `net.ErrorAddressInUse` | 6 |
| `net.ErrorSocketTableFull` | 7, an accepted connection that found no free handle and was closed |

```cx
package main

import "sys/net"

var buffer [1024]ui8

func main() { global buffer
	var listener i32 = net.TCPListen("127.0.0.1", 9000)
	var count i32
	var handle i32
	var trigger i32
	var message i32
	var detail i32
	var length i32
	var queued i32
	var i i32
	for true {
		count = net.Update(1000)
		for i = 0; i < count; i++ {
			handle, trigger, message, detail = net.ReadyNext()
			if trigger == net.TriggerData {
				length = net.Read(handle, message, buffer, 0)
				queued = net.Write(handle, buffer, length) // echo
			}
		}
	}
}
```

## The update

`net.Update` does these steps, in order.

1. Frees the receive ring bytes of the batch before, so the readers waiting
   for space go on.
2. Hands what each socket was written since the last update to its writer.
   It waits for a writer still sending the update before, which only a
   peer that stopped reading makes slow. It does not wait for a socket set
   with `net.WriteWaitSet`.
3. Waits up to `waitMilliseconds` when nothing has arrived.
4. Reads the clock.
5. Takes what arrived: the events the socket goroutines put on the arrival
   channel up to its length at that moment, a listen or UDP dial result, and
   the dropped counts.
6. Gives each accepted connection the lowest free handle, in the order of
   the listener handles and then of acceptance.
7. Advances the timer wheel to the clock and adds a timeout entry for each
   timeout that expired.
8. Sorts the batch by socket handle, stable, so the entries of one socket
   keep their arrival order (decision D49).

Every step works on the entries and the sockets that have one, never on the
open sockets as a whole, so the work of an update grows with the ready count
and not with the number of sockets. `TestIntegrationNetUpdateWorkGrowsWithReady` in
`t1-cx-library-networkbatch` counts it, and `BenchmarkNetUpdate` times it. Measured on an
Intel i7-3770S, the time of `net.Update` alone, in ns:

| Sockets open | 1 ready | 16 ready | 64 ready |
| --- | --- | --- | --- |
| 16 | 2800 | 9100 | |
| 256 | 2900 | 9600 | 45500 |
| 1000 | 2800 | 10600 | 45100 |

## The runtime

The runtime is `t1-cx-library-networkbatch`, which needs no compiler. Each socket has one
reader goroutine, which Go's netpoller parks until data comes (epoll, kqueue
or IOCP), and one writer goroutine. A reader reads into the socket's receive
ring of 16 KiB and puts one event on the arrival channel, of 4096 events.
The update drains the channel into the batch. Handles, the ring, the send
buffers and the batch are fixed in size and made once, when the run of a
program with the library starts or when a socket opens. Each run has its own
`networkbatch.NetState`, so programs that run at the same time in one process,
as with `cx.ProgramRun`, share no handle, batch or clock, and the end of one
closes only its own sockets. A program its host stops leaves its `net.Update`
at once.

| Limit | Size |
| --- | --- |
| handles | 1023, `NetSocketCountMax` |
| receive ring per socket | 16 KiB, `NetRingSizeBytes` |
| written per socket between two updates | 16 KiB, `NetSendSizeBytes` |
| arrival channel | 4096 events, `NetArrivalCountMax` |
| UDP peers | 1023, `NetPeerCountMax` |

When a ring or the channel is full, a TCP reader stops reading its socket
until an update frees space, and TCP flow control slows the peer. A UDP
datagram that does not fit is dropped and counted in a dropped entry
(decision D50). Only the program takes and frees handles: an open takes the
lowest free one, an update numbers the accepted connections, and a close
frees it at once. An event of a socket the program closed is dropped, and a
handle opened again never meets one of the old socket.

`net.Write` queues nothing before the program has seen the socket connected,
accepted or bound, so how much a program may write depends only on what it
has seen. A UDP peer is numbered the first time the program meets its
address, in a received datagram or `net.UDPPeerResolve`, so peers too depend
only on the batches.

## The replay record

Every update is the only point where the network reaches a program, so the
batches are the whole network input of a run. A live run writes them with
`--net-record`, and a replay reads them with `--net-replay`, opens no socket
and prints what the live run printed, on the old loop and on vm (decisions
D48 and D53).

```
cx --enable=net --net-record=tests/integration/test-net-tcp.netreplay tests/integration/test-net-tcp.cx
cx --enable=net --net-replay=tests/integration/test-net-tcp.netreplay tests/integration/test-net-tcp.cx
```

A program built with `cx build` takes no cx flags, so it replays the record
the environment variable `CX_NET_REPLAY` names. A native executable of
`cx build --target=llvm` does the same.


The record is a text sections file. The `updates` section has one line per
update, `u number clock`, with the clock reading the update gave (decision
D51), and after it one line per entry of its batch,
`e handle trigger detail peer payload`. The peer is the UDP address of a data
entry or `-`, and the payload the quoted bytes of a data entry or `-`.

```
[format] version
1

[updates] kind fields
u 1 1
e 1 4 38221 - -
u 2 2
e 1 2 3 - -
e 2 3 0 - -
u 3 2
e 3 1 2 - "hi"
```

A replay checks nothing the program sends, which is not output. A program
that asks for an update past the end of the record, or whose record names a
socket it did not open, ends with a runtime error, since it is not the
program that was recorded. The execution records replay the record beside a program,
see [ExecutionRecords.md](ExecutionRecords.md).

## Slow peers

An update waits for a peer that has not taken the bytes written before, so
one peer that stops reading stops the program and all its connections. A
server with more than one peer turns the wait off, right after
`net.TriggerAccepted` or `net.TCPDial`.

```
set = net.WriteWaitSet(handle, false)
```

`net.Write` then takes one block of 16 KiB while the block before is being
sent, and after that returns 0. A `net.TriggerSent` entry says there is room
again. A program that ignores what `net.Write` returns loses bytes, so the
wait stays on unless a program turns it off. `net.Close` does not wait
either. The rest is sent in the background for up to 30 seconds.

A program that passes data from one connection to another, such as a proxy,
also has to stop the fast side, or its memory fills. `net.ReadPauseSet`
does that. At most one receive ring still arrives, then TCP slows the peer.
A pause also holds back `net.TriggerClosed` while the ring is full.
`tests/integration/test-net-stall.cx` shows both.

## Timeouts

`net.TimeoutSet` keeps one timeout per handle in a hashed timer wheel of 256
slots of one millisecond (Varghese and Lauck, "Hashed and hierarchical timing
wheels", SOSP 1987). Starting and stopping cost O(1), and an update costs the
slots it passes, at most one turn, and the timeouts in them. A timeout
expires at the first update whose clock reading is at or past it, as a
timeout entry. The clock is the monotonic time since the run started, read
once per update (decision D51).

## Allocations

`net.Update`, `net.ReadyCount`, `net.ReadyNext`, `net.Clock`, `net.Read`,
`net.Write`, `net.UDPReadFrom` and `net.UDPWriteTo` make no Go allocation.
`TestIntegrationNetUpdateAllocs` in `t1-cx-library-networkbatch` requires 0 for an update with data on
four sockets, the reads and the writes, and `TestFunctionalRunNetAllocs` and
`TestFunctionalRunVmNetAllocs` in `t11-cx-command-cx` require 0 for a CX program that calls them
on the old loop and on vm. Opening a socket allocates its buffers, its
goroutines and Go's `net.Conn`, VMALLOC-018, and so does `net.UDPPeerResolve`
parsing its address. Those happen in the open, not in an update.

## The vm

Every function runs on vm, as the image opcodes `ir.OpcodeNetUpdate` to
`ir.OpcodeNetUDPPeerResolve`, which the vm runs directly from
`t3-cx-runtime-vm/net-opcode-run.go`. A core built without `cxcorelibrarynet`
leaves that file out by the `cxcore` tag, so it links no socket code. A
`str` input is read from the data segment,
and a buffer is lowered as the address and the byte size of the array, which
the vm form reads or fills in place, as the old loop does. A program that
builds an address with `sprintf` does not lower, which is why the address
functions take the host and the port apart.

## Native

The native form of each function is a C function of the LLVM runtime,
`cx_rt_net_update` and so on in `t3-cx-compiler-llvm/runtime.c.txt`, which
runs the batches as t1-cx-library-networkbatch does. It polls the sockets with `poll`, and
with `WSAPoll` of Winsock on Windows, when the program calls `net.Update`,
instead of reading them in goroutines, and it sends what a batch wrote at
the next update. With `CX_NET_REPLAY` it reads the batches from the record
and opens no socket, so the execution records check the native form of
the net programs. It cannot write a record.

## js/wasm

The library compiles for js/wasm. A page that provides `globalThis.vnet`,
the virtual loopback of [bottle](https://github.com/0magnet/bottle)
(`vnet.js`), shares one loopback between every wasm instance on the page.
There TCP on a loopback address, `127.0.0.1`, `localhost` or `::1`, listens
and dials on vnet (`net-socket-open_js.go`), so a CX server in one process is
dialed by another CX process or by the page, such as the browser window of
the playground workstation. A listen on port 0 takes a free port from 49152
up. Every other address, UDP, and a page without vnet use Go's `net`
package, which on js/wasm is an in process fake that exists for tests
(`net_fake.go`), so a program reaches only sockets it opened itself. A
browser has no TCP or UDP of its own. A real peer needs a relay the page
reaches over a WebSocket, which is not built.

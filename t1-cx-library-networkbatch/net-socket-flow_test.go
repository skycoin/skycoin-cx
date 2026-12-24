package networkbatch

import (
	"bytes"
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

// testAccept connects a peer to a listener of s and returns the peer and the
// handle of the program's side.
func testAccept(t *testing.T, s *NetState, listener int32, port int32) (net.Conn, int32) {
	t.Helper()
	peer, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(int(port)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := peer.Close(); err != nil {
			t.Log(err)
		}
	})
	accepted, _ := testFind(testUpdateUntil(t, s, func(entries []testEntry) bool {
		_, found := testFind(entries, listener, NetTriggerAccepted)
		return found
	}), listener, NetTriggerAccepted)
	return peer, accepted.detail
}

// testStall writes to handle until its peer takes nothing more, and returns
// the bytes net.Write queued.
func testStall(t *testing.T, s *NetState, handle int32) int {
	t.Helper()
	chunk := bytes.Repeat([]byte{'x'}, NetSendSizeBytes)
	total, quiet := 0, 0
	for quiet < 20 {
		queued := s.NetWrite(handle, chunk)
		total += int(queued)
		quiet++
		if queued > 0 {
			quiet = 0
		}
		began := time.Now()
		testUpdate(t, s, 10)
		if spent := time.Since(began); spent > 2*time.Second {
			t.Fatalf("an update took %v for a peer that does not read", spent)
		}
		if total > 512<<20 {
			t.Fatal("512 MiB were taken for a peer that does not read")
		}
	}
	return total
}

func TestIntegrationNetWriteNoWaitStalledPeer(t *testing.T) {
	s := testRunStart(t, NetModeLive, "")
	listener, port := testListen(t, s)
	stalled, stalledHandle := testAccept(t, s, listener, port)
	reading, readingHandle := testAccept(t, s, listener, port)
	if !s.NetWriteWaitSet(stalledHandle, false) || s.NetWriteWaitSet(listener, false) {
		t.Fatal("NetWriteWaitSet is for a TCP connection")
	}
	total := testStall(t, s, stalledHandle)
	if s.NetWriteWaitSet(stalledHandle, true) {
		t.Fatal("NetWriteWaitSet after a write")
	}
	s.NetWrite(readingHandle, []byte("hello"))
	testUpdate(t, s, 0)
	answer := make([]byte, 5)
	if err := reading.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(reading, answer); err != nil || string(answer) != "hello" {
		t.Fatalf("the other connection got %q, %v", answer, err)
	}
	// The close does not wait either, and every byte still arrives.
	began := time.Now()
	s.NetClose(stalledHandle)
	if spent := time.Since(began); spent > time.Second {
		t.Fatalf("the close took %v", spent)
	}
	if err := stalled.SetReadDeadline(time.Now().Add(20 * time.Second)); err != nil {
		t.Fatal(err)
	}
	received, err := io.Copy(io.Discard, stalled)
	if err != nil || int(received) != total {
		t.Fatalf("the peer got %d of %d bytes, %v", received, total, err)
	}
}

func TestIntegrationNetTriggerSentResumesWrites(t *testing.T) {
	s := testRunStart(t, NetModeLive, "")
	listener, port := testListen(t, s)
	peer, handle := testAccept(t, s, listener, port)
	s.NetWriteWaitSet(handle, false)
	total := testStall(t, s, handle)
	go func() {
		if _, err := io.Copy(io.Discard, peer); err != nil {
			t.Log(err)
		}
	}()
	testUpdateUntil(t, s, func(entries []testEntry) bool {
		_, found := testFind(entries, handle, NetTriggerSent)
		return found
	})
	if s.NetWrite(handle, []byte("more")) != 4 {
		t.Fatalf("no write after NetTriggerSent, %d bytes before", total)
	}
}

func TestIntegrationNetReadPause(t *testing.T) {
	s := testRunStart(t, NetModeLive, "")
	listener, port := testListen(t, s)
	peer, handle := testAccept(t, s, listener, port)
	if !s.NetReadPauseSet(handle, true) || s.NetReadPauseSet(listener, true) {
		t.Fatal("NetReadPauseSet is for a TCP connection")
	}
	sent := bytes.Repeat([]byte("0123456789abcdef"), 16<<10)
	written := make(chan error, 1)
	go func() {
		_, err := peer.Write(sent)
		written <- err
	}()
	var received []byte
	for range 20 {
		received = append(received, testPayload(testUpdate(t, s, 20), handle)...)
	}
	if len(received) == 0 || len(received) > NetRingSizeBytes {
		t.Fatalf("a paused socket showed %d bytes", len(received))
	}
	s.NetReadPauseSet(handle, false)
	for deadline := time.Now().Add(10 * time.Second); len(received) < len(sent) && time.Now().Before(deadline); {
		received = append(received, testPayload(testUpdate(t, s, 20), handle)...)
	}
	if !bytes.Equal(received, sent) {
		t.Fatalf("received %d of %d bytes, or others", len(received), len(sent))
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
}

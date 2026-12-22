package cx

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-runtime-sandbox"
)

// programRunNetDeadline is how long a test waits for a program that must
// answer or end, far more than any needs.
const programRunNetDeadline = 20 * time.Second

// programRunNetServerSource prints its port and sends back what it reads,
// one byte of it changed to mark. Its update waits an hour, so only a socket
// or the stop of its run wakes it.
func programRunNetServerSource(mark byte) string {
	return fmt.Sprintf(`package main

import "sys/net"

var buffer [64]ui8

func main() { global buffer
	var listener i32 = net.TCPListen("127.0.0.1", 0)
	var handle i32
	var trigger i32
	var message i32
	var detail i32
	var length i32
	var count i32
	var i i32
	for true {
		count = net.Update(3600000)
		for i = 0; i < count; i++ {
			handle, trigger, message, detail = net.ReadyNext()
			if trigger == net.TriggerListening {
				printf("listening %%d\n", detail)
			}
			if trigger == net.TriggerData {
				length = net.Read(handle, message, buffer, 0)
				buffer[0] = %dUB
				length = net.Write(handle, buffer, length)
			}
		}
	}
}
`, mark)
}

// programRunNetClientSource sends rounds messages to port, prints the first
// byte of each answer and ends, with its connection left open.
func programRunNetClientSource(port int, rounds int) string {
	return fmt.Sprintf(`package main

import "sys/net"

var buffer [64]ui8

func main() { global buffer
	var client i32 = net.TCPDial("127.0.0.1", %d)
	var handle i32
	var trigger i32
	var message i32
	var detail i32
	var length i32
	var count i32
	var i i32
	var rounds i32
	for rounds < %d {
		count = net.Update(1000)
		for i = 0; i < count; i++ {
			handle, trigger, message, detail = net.ReadyNext()
			if trigger == net.TriggerData {
				length = net.Read(handle, message, buffer, 0)
				rounds = rounds + 1
				printf("round %%d answer %%d\n", rounds, ui8.i32(buffer[0]))
			}
			if trigger == net.TriggerData || trigger == net.TriggerConnected {
				length = net.Write(client, buffer, 8)
			}
			if trigger == net.TriggerError || trigger == net.TriggerClosed {
				printf("trigger %%d detail %%d\n", trigger, detail)
				rounds = 1000000
			}
		}
	}
}
`, port, rounds)
}

// programRunNetProcess is a program that runs in this process beside others.
type programRunNetProcess struct {
	programRunNetProcessLines chan string
	programRunNetProcessCode  chan int
	programRunNetProcessStop  context.CancelFunc
}

// programRunNetProcessStart runs source on executor through ProgramRun in a
// sandbox of its own and stops it at the end of the test.
func programRunNetProcessStart(t *testing.T, executor string, source string) *programRunNetProcess {
	t.Helper()
	return programRunFileProcessStart(t, executor, t.TempDir(), nil, source)
}

// programRunFileProcessStart is programRunNetProcessStart in the sandbox dir, or
// on fileSystem when it is not nil.
func programRunFileProcessStart(t *testing.T, executor string, dir string, fileSystem sandbox.FileSystem, source string) *programRunNetProcess {
	t.Helper()
	program := programRunTestProgramWrite(t, t.TempDir(), "net.cx", source)
	ctx, cancel := context.WithCancel(context.Background())
	process := &programRunNetProcess{make(chan string, 64), make(chan int, 1), cancel}
	reader, writer := io.Pipe()
	go func() {
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			process.programRunNetProcessLines <- scanner.Text()
		}
		close(process.programRunNetProcessLines)
	}()
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		code := ProgramRun([]string{"--enable=file,net", "--output-mode=instant", "--executor=" + executor, "--sandbox=" + dir, program}, ProgramRunOptions{ProgramRunOptionsStdoutWriter: writer, ProgramRunOptionsStderrWriter: writer, ProgramRunOptionsStopContext: ctx, ProgramRunOptionsFileSystem: fileSystem})
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
		process.programRunNetProcessCode <- code
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-ended:
		case <-time.After(programRunNetDeadline):
			t.Error("a program still runs at the end of the test")
		}
	})
	return process
}

// programRunNetProcessLine returns the next line the program prints.
func (process *programRunNetProcess) programRunNetProcessLine(t *testing.T) string {
	t.Helper()
	select {
	case line, open := <-process.programRunNetProcessLines:
		if !open {
			t.Fatal("the program ended before it printed a line")
		}
		return line
	case <-time.After(programRunNetDeadline):
		t.Fatal("the program printed nothing, so it waits for another program")
	}
	return ""
}

// programRunNetProcessPort returns the port a server program prints.
func (process *programRunNetProcess) programRunNetProcessPort(t *testing.T) int {
	t.Helper()
	line := process.programRunNetProcessLine(t)
	port, err := strconv.Atoi(strings.TrimPrefix(line, "listening "))
	if err != nil {
		t.Fatalf("the server printed %q", line)
	}
	return port
}

// programRunNetProcessEnd fails unless the program ends with code.
func (process *programRunNetProcess) programRunNetProcessEnd(t *testing.T, code int) {
	t.Helper()
	select {
	case ended := <-process.programRunNetProcessCode:
		if ended != code {
			t.Fatalf("the program returned %d, want %d", ended, code)
		}
	case <-time.After(programRunNetDeadline):
		t.Fatal("the program did not end")
	}
}

// programRunNetAnswer sends two bytes on connection and fails unless the
// server answers with mark.
func programRunNetAnswer(t *testing.T, connection net.Conn, mark byte) {
	t.Helper()
	if err := connection.SetDeadline(time.Now().Add(programRunNetDeadline)); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Write([]byte("ab")); err != nil {
		t.Fatal(err)
	}
	var answer [2]byte
	if _, err := io.ReadFull(connection, answer[:]); err != nil {
		t.Fatal(err)
	}
	if answer != [2]byte{mark, 'b'} {
		t.Fatalf("answer %q, want %q", answer, [2]byte{mark, 'b'})
	}
}

// programRunNetDial connects to the server program on port.
func programRunNetDial(t *testing.T, port int) net.Conn {
	t.Helper()
	connection, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), programRunNetDeadline)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := connection.Close(); err != nil {
			t.Error(err)
		}
	})
	return connection
}

// A client program talks to a server program of the same process, and a
// client that ends leaves the server to the next one, on either loop.
func TestIntegrationProgramRunNetServerAndClient(t *testing.T) {
	for _, executors := range [][2]string{{"old", "old"}, {"vm", "vm"}, {"old", "vm"}, {"vm", "old"}} {
		t.Run(executors[0]+"-"+executors[1], func(t *testing.T) {
			server := programRunNetProcessStart(t, executors[0], programRunNetServerSource('s'))
			port := server.programRunNetProcessPort(t)
			for range 2 {
				client := programRunNetProcessStart(t, executors[1], programRunNetClientSource(port, 5))
				for round := 1; round <= 5; round++ {
					if line, want := client.programRunNetProcessLine(t), fmt.Sprintf("round %d answer %d", round, 's'); line != want {
						t.Fatalf("the client printed %q, want %q", line, want)
					}
				}
				client.programRunNetProcessEnd(t, valuetypes.CXSuccess)
			}
			server.programRunNetProcessStop()
			server.programRunNetProcessEnd(t, valuetypes.CXRuntimeStopped)
		})
	}
}

// Two server programs answer on their own ports. The stop of one ends its
// wait at once and closes its sockets, and the connections of the other stay.
func TestIntegrationProgramRunNetStopOneServer(t *testing.T) {
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			first := programRunNetProcessStart(t, executor, programRunNetServerSource('1'))
			firstPort := first.programRunNetProcessPort(t)
			second := programRunNetProcessStart(t, executor, programRunNetServerSource('2'))
			secondPort := second.programRunNetProcessPort(t)
			firstConnection, secondConnection := programRunNetDial(t, firstPort), programRunNetDial(t, secondPort)
			programRunNetAnswer(t, firstConnection, '1')
			programRunNetAnswer(t, secondConnection, '2')

			first.programRunNetProcessStop()
			first.programRunNetProcessEnd(t, valuetypes.CXRuntimeStopped)
			if _, err := firstConnection.Read(make([]byte, 1)); err == nil {
				t.Error("the connection of the stopped server is open")
			}
			if connection, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(firstPort))); err == nil {
				t.Error("the listener of the stopped server is open", connection.Close())
			}
			programRunNetAnswer(t, secondConnection, '2')
			programRunNetAnswer(t, programRunNetDial(t, secondPort), '2')
		})
	}
}

// Many server programs run at once and each answers with its own mark.
func TestIntegrationProgramRunNetManyServers(t *testing.T) {
	var connections []net.Conn
	const servers = 8
	for index := range servers {
		server := programRunNetProcessStart(t, []string{"old", "vm"}[index%2], programRunNetServerSource(byte('A'+index)))
		connections = append(connections, programRunNetDial(t, server.programRunNetProcessPort(t)))
	}
	for range 10 {
		for index, connection := range connections {
			programRunNetAnswer(t, connection, byte('A'+index))
		}
	}
}

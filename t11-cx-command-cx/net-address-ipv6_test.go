package cx

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A program listens on and dials the IPv6 loopback by a host with colons,
// which the net library joins with its port in brackets.
func TestIntegrationNetAddressIPv6Host(t *testing.T) {
	probe, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skipf("no IPv6 loopback here: %v", err)
	}
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(t.TempDir(), "ipv6.cx")
	source := `package main
import "sys/net"
func main() {
	var listener i32 = net.TCPListen("::1", 0)
	var client i32
	var done bool
	var count i32
	var handle i32
	var trigger i32
	var message i32
	var detail i32
	var i i32
	var updates i32
	for done == false && updates < 500 {
		count = net.Update(20)
		updates++
		for i = 0; i < count; i++ {
			handle, trigger, message, detail = net.ReadyNext()
			if trigger == net.TriggerListening {
				client = net.TCPDial("::1", detail)
			}
			if trigger == net.TriggerConnected {
				printf("connected\n")
				done = true
			}
		}
	}
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "--enable=net", program)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	if err != nil || string(output) != "connected\n" {
		t.Fatalf("cx: %v\n%s", err, output)
	}
}

package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Collections of a heap with more objects to walk at once than the work
// queue holds, and more pointers into an object pending at once than the
// views hold, keep every node, str, and element the pointers name with what
// it points to.
func TestIntegrationGarbageCollectorWideHeap(t *testing.T) {
	program := filepath.Join(t.TempDir(), "wide.cx")
	source := `package main
import "sys/string"
type Node struct {
	v    i32
	next *Node
}
func nodeMake(v i32) (n *Node) {
	var node Node
	node.v = v
	n = &node
}
func main() {
	var nodes []*Node
	var values []Node
	var element Node
	var inside []*Node
	var names []str
	var i i32
	for i = 0; i < 20000; i++ {
		nodes = append(nodes, nodeMake(i))
		names = append(names, sprintf("n%d", i))
	}
	for i = 0; i < 100000; i++ {
		element.v = i
		element.next = nodeMake(i + 1000000)
		values = append(values, element)
	}
	for i = 0; i < 100000; i++ {
		inside = append(inside, &values[i])
	}
	var empty []Node
	values = empty
	var garbage str
	for i = 0; i < 200000; i++ {
		garbage = sprintf("garbage%d", i)
	}
	var bad i32
	for i = 0; i < 100000; i++ {
		if inside[i].v != i || inside[i].next.v != i+1000000 {
			bad++
		}
	}
	for i = 0; i < 20000; i++ {
		if nodes[i].v != i {
			bad++
		}
		if !string.EqualityByByteValue(names[i], sprintf("n%d", i)) {
			bad++
		}
	}
	printf("bad %d\n", bad)
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "-heap-max", "16M", program)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	if err != nil || string(output) != "bad 0\n" {
		t.Fatalf("cx: %v\n%s", err, output)
	}
}

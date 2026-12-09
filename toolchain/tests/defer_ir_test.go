package tests

import (
	"blom/driver"
	"strings"
	"testing"
)

func TestDeferIRSkipsUnreachableStatements(t *testing.T) {
	il, err := driver.EmitIR("testdata/defer_unreachable.blom", driver.Options{})
	if err != nil {
		t.Fatal(err)
	}

	const signature = "function $dead()"
	start := strings.Index(il, signature)
	if start < 0 {
		t.Fatalf("generated IR has no dead function:\n%s", il)
	}
	function := il[start+len(signature):]
	end := strings.Index(function, "\n}")
	if end < 0 {
		t.Fatalf("generated IR has an unterminated dead function:\n%s", il)
	}
	function = function[:end]

	for _, call := range []struct {
		name string
		want int
	}{
		{name: "cleanup", want: 1},
		{name: "unregistered", want: 0},
	} {
		got := strings.Count(function, "call $"+call.name+"(")
		if got != call.want {
			t.Errorf("dead function contains %d calls to %s, want %d:\n%s", got, call.name, call.want, function)
		}
	}
}

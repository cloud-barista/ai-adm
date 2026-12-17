package compose

import "testing"

func TestParsePSLinesAndArray(t *testing.T) {
	lines := "{\"Service\":\"a\",\"State\":\"running\",\"Health\":\"healthy\"}\n{\"Service\":\"b\",\"State\":\"exited\"}\n"
	cs, err := ParsePS([]byte(lines))
	if err != nil || len(cs) != 2 || cs[1].State != "exited" {
		t.Fatalf("lines: %v %v", cs, err)
	}
	cs, err = ParsePS([]byte(`[{"Service":"a","State":"running"}]`))
	if err != nil || len(cs) != 1 {
		t.Fatalf("array: %v %v", cs, err)
	}
	if cs, err = ParsePS(nil); err != nil || cs != nil {
		t.Fatalf("empty: %v %v", cs, err)
	}
	if _, err = ParsePS([]byte("not json")); err == nil {
		t.Fatal("garbage must be an error")
	}
}

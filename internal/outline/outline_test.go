package outline

import "testing"

// TestScan finds definitions by language and skips C's keywords; an unknown kind of file has none.
func TestScan(t *testing.T) {
	c := Scan("k.c", "int helper(int x) {\n  if (x) {\n}\nvoid kmain(void)\n{\n")
	if len(c) != 2 || c[0].Name != "helper" || c[1].Name != "kmain" || c[1].Line != 3 || c[0].Kind != "function" {
		t.Errorf("C: %+v", c)
	}
	asm := Scan("boot.S", "_start:\n  call kmain\n.loop:\n")
	if len(asm) != 2 || asm[0].Name != "_start" || asm[1].Name != ".loop" || asm[0].Kind != "label" {
		t.Errorf("assembly: %+v", asm)
	}
	md := Scan("n.md", "# Top\n## Sub\n")
	if len(md) != 2 || md[1].Name != "Sub" || md[1].Depth != 1 {
		t.Errorf("Markdown: %+v", md)
	}
	if Scan("x.bin", "main:\n") != nil {
		t.Error("an unknown file has definitions")
	}
}

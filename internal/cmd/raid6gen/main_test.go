package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunUnrollMatchesUnrollAwk(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "int.uc")
	outPath := filepath.Join(dir, "int4.c")
	err := os.WriteFile(inPath, []byte("/* int$#.c literal $* */\n\twp$$ = 0;\n"), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if err := runUnroll(inPath, outPath, 4); err != nil {
		t.Fatalf("runUnroll() failed: %v", err)
	}
	gotBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"/* int4.c literal $ */",
		"\twp0 = 0;",
		"\twp1 = 0;",
		"\twp2 = 0;",
		"\twp3 = 0;",
		"",
	}, "\n")
	if string(gotBytes) != want {
		t.Fatalf("runUnroll() mismatch:\ngot:\n%s\nwant:\n%s", string(gotBytes), want)
	}
}

func TestRunTablesSupportsLinux6AndLinux7Headers(t *testing.T) {
	dir := t.TempDir()

	mktables6 := filepath.Join(dir, "mktables6.c")
	out6 := filepath.Join(dir, "tables6.c")
	if err := os.WriteFile(mktables6, []byte(`printf("#include <linux/raid/pq.h>\n");`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runTables(mktables6, out6); err != nil {
		t.Fatalf("runTables(6.x) failed: %v", err)
	}
	got6, err := os.ReadFile(out6)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got6), "#ifdef __KERNEL__\n#include <linux/export.h>\n#endif\n#include <linux/raid/pq.h>\n") {
		t.Fatalf("unexpected Linux 6.x header in tables.c:\n%.120s", string(got6))
	}

	mktables7 := filepath.Join(dir, "mktables7.c")
	out7 := filepath.Join(dir, "tables7.c")
	if err := os.WriteFile(mktables7, []byte(`printf("#include \"algos.h\"\n");`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runTables(mktables7, out7); err != nil {
		t.Fatalf("runTables(7.x) failed: %v", err)
	}
	got7, err := os.ReadFile(out7)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got7), "#include <linux/export.h>\n#include \"algos.h\"\n") {
		t.Fatalf("unexpected Linux 7.x header in tables.c:\n%.120s", string(got7))
	}
	for _, sym := range []string{
		"EXPORT_SYMBOL(raid6_gfmul);",
		"EXPORT_SYMBOL(raid6_vgfmul);",
		"EXPORT_SYMBOL(raid6_gfexp);",
		"EXPORT_SYMBOL(raid6_gflog);",
		"EXPORT_SYMBOL(raid6_gfinv);",
		"EXPORT_SYMBOL(raid6_gfexi);",
	} {
		if !strings.Contains(string(got7), sym) {
			t.Errorf("tables.c missing %q", sym)
		}
	}
	// Verify GF(2^8) polynomial x^8 + x^4 + x^3 + x^2 + 1 (0x1d):
	// gfmul(2, 0x80) == 0x1d, gfpow(2, 255) == 1, gfmul(x, gfinv(x)) == 1.
	if got := gfmul(2, 0x80); got != 0x1d {
		t.Fatalf("gfmul(2, 0x80) = 0x%02x, want 0x1d", got)
	}
	for x := 1; x < 256; x++ {
		if prod := gfmul(uint8(x), gfpow(uint8(x), 254)); prod != 1 {
			t.Fatalf("x=0x%02x: x * x^254 = 0x%02x, want 1", x, prod)
		}
	}
}

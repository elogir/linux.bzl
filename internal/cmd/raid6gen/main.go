package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	mode := flag.String("mode", "", "generation mode: unroll or tables")
	inPath := flag.String("in", "", "input .uc template or mktables.c source")
	outPath := flag.String("out", "", "generated .c output path")
	unrollN := flag.Int("n", 0, "unroll factor N for mode=unroll")
	flag.Parse()

	if *outPath == "" {
		fmt.Fprintln(os.Stderr, "-out is required")
		os.Exit(2)
	}
	var err error
	switch *mode {
	case "unroll":
		if *inPath == "" || *unrollN <= 0 {
			fmt.Fprintln(os.Stderr, "-in and positive -n are required for -mode=unroll")
			os.Exit(2)
		}
		err = runUnroll(*inPath, *outPath, *unrollN)
	case "tables":
		if *inPath == "" {
			fmt.Fprintln(os.Stderr, "-in (mktables.c) is required for -mode=tables")
			os.Exit(2)
		}
		err = runTables(*inPath, *outPath)
	default:
		fmt.Fprintf(os.Stderr, "unsupported -mode %q (expected unroll or tables)\n", *mode)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "raid6gen: %v\n", err)
		os.Exit(1)
	}
}

func runUnroll(inPath, outPath string, n int) error {
	file, err := os.Open(inPath)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}

	var out strings.Builder
	nStr := strconv.Itoa(n)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		rep := 1
		if strings.Contains(line, "$$") {
			rep = n
		}
		for i := 0; i < rep; i++ {
			expanded := strings.ReplaceAll(line, "$$", strconv.Itoa(i))
			expanded = strings.ReplaceAll(expanded, "$#", nStr)
			expanded = strings.ReplaceAll(expanded, "$*", "$")
			out.WriteString(expanded)
			out.WriteByte('\n')
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return os.WriteFile(outPath, []byte(out.String()), 0o644)
}

func gfmul(a, b uint8) uint8 {
	var v uint8
	for b != 0 {
		if (b & 1) != 0 {
			v ^= a
		}
		if (a & 0x80) != 0 {
			a = (a << 1) ^ 0x1d
		} else {
			a <<= 1
		}
		b >>= 1
	}
	return v
}

func gfpow(a uint8, b int) uint8 {
	v := uint8(1)
	b %= 255
	if b < 0 {
		b += 255
	}
	for b != 0 {
		if (b & 1) != 0 {
			v = gfmul(v, a)
		}
		a = gfmul(a, a)
		b >>= 1
	}
	return v
}

func runTables(mktablesPath, outPath string) error {
	mktablesBytes, err := os.ReadFile(mktablesPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}

	var out strings.Builder
	if strings.Contains(string(mktablesBytes), `\"algos.h\"`) {
		out.WriteString("#include <linux/export.h>\n")
		out.WriteString("#include \"algos.h\"\n")
	} else {
		out.WriteString("#ifdef __KERNEL__\n")
		out.WriteString("#include <linux/export.h>\n")
		out.WriteString("#endif\n")
		out.WriteString("#include <linux/raid/pq.h>\n")
	}

	var exptbl [256]uint8
	var invtbl [256]uint8

	out.WriteString("\nconst u8  __attribute__((aligned(256)))\nraid6_gfmul[256][256] =\n{\n")
	for i := 0; i < 256; i++ {
		out.WriteString("\t{\n")
		for j := 0; j < 256; j += 8 {
			out.WriteString("\t\t")
			for k := 0; k < 8; k++ {
				sep := ' '
				if k == 7 {
					sep = '\n'
				}
				fmt.Fprintf(&out, "0x%02x,%c", gfmul(uint8(i), uint8(j+k)), sep)
			}
		}
		out.WriteString("\t},\n")
	}
	out.WriteString("};\nEXPORT_SYMBOL(raid6_gfmul);\n")

	out.WriteString("\nconst u8  __attribute__((aligned(256)))\nraid6_vgfmul[256][32] =\n{\n")
	for i := 0; i < 256; i++ {
		out.WriteString("\t{\n")
		for j := 0; j < 16; j += 8 {
			out.WriteString("\t\t")
			for k := 0; k < 8; k++ {
				sep := ' '
				if k == 7 {
					sep = '\n'
				}
				fmt.Fprintf(&out, "0x%02x,%c", gfmul(uint8(i), uint8(j+k)), sep)
			}
		}
		for j := 0; j < 16; j += 8 {
			out.WriteString("\t\t")
			for k := 0; k < 8; k++ {
				sep := ' '
				if k == 7 {
					sep = '\n'
				}
				fmt.Fprintf(&out, "0x%02x,%c", gfmul(uint8(i), uint8((j+k)<<4)), sep)
			}
		}
		out.WriteString("\t},\n")
	}
	out.WriteString("};\nEXPORT_SYMBOL(raid6_vgfmul);\n")

	v := uint8(1)
	out.WriteString("\nconst u8 __attribute__((aligned(256)))\nraid6_gfexp[256] =\n{\n")
	for i := 0; i < 256; i += 8 {
		out.WriteString("\t")
		for j := 0; j < 8; j++ {
			exptbl[i+j] = v
			sep := ' '
			if j == 7 {
				sep = '\n'
			}
			fmt.Fprintf(&out, "0x%02x,%c", v, sep)
			v = gfmul(v, 2)
			if v == 1 {
				v = 0
			}
		}
	}
	out.WriteString("};\nEXPORT_SYMBOL(raid6_gfexp);\n")

	out.WriteString("\nconst u8 __attribute__((aligned(256)))\nraid6_gflog[256] =\n{\n")
	for i := 0; i < 256; i += 8 {
		out.WriteString("\t")
		for j := 0; j < 8; j++ {
			v = 255
			for k := 0; k < 256; k++ {
				if exptbl[k] == uint8(i+j) {
					v = uint8(k)
					break
				}
			}
			sep := ' '
			if j == 7 {
				sep = '\n'
			}
			fmt.Fprintf(&out, "0x%02x,%c", v, sep)
		}
	}
	out.WriteString("};\nEXPORT_SYMBOL(raid6_gflog);\n")

	out.WriteString("\nconst u8 __attribute__((aligned(256)))\nraid6_gfinv[256] =\n{\n")
	for i := 0; i < 256; i += 8 {
		out.WriteString("\t")
		for j := 0; j < 8; j++ {
			v = gfpow(uint8(i+j), 254)
			invtbl[i+j] = v
			sep := ' '
			if j == 7 {
				sep = '\n'
			}
			fmt.Fprintf(&out, "0x%02x,%c", v, sep)
		}
	}
	out.WriteString("};\nEXPORT_SYMBOL(raid6_gfinv);\n")

	out.WriteString("\nconst u8 __attribute__((aligned(256)))\nraid6_gfexi[256] =\n{\n")
	for i := 0; i < 256; i += 8 {
		out.WriteString("\t")
		for j := 0; j < 8; j++ {
			sep := ' '
			if j == 7 {
				sep = '\n'
			}
			fmt.Fprintf(&out, "0x%02x,%c", invtbl[exptbl[i+j]^1], sep)
		}
	}
	out.WriteString("};\nEXPORT_SYMBOL(raid6_gfexi);\n")

	return os.WriteFile(outPath, []byte(out.String()), 0o644)
}

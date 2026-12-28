package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var defineRE = regexp.MustCompile(`^\s*#\s*define\s+([A-Za-z0-9_]+)\b(.*)$`)
var featureValueExprRE = regexp.MustCompile(`\(([0-9*+ ]+)\)`)

type flagEntry struct {
	name  string
	value string
}

func main() {
	cpufeatures := flag.String("cpufeatures", "", "arch/x86/include/asm/cpufeatures.h input")
	vmxfeatures := flag.String("vmxfeatures", "", "arch/x86/include/asm/vmxfeatures.h input")
	out := flag.String("out", "", "Generated capflags.c output")
	cpuFeatureNamesOut := flag.String("cpu_feature_names_out", "", "Generated objtool cpu-feature-names.c output")
	flag.Parse()

	if *cpuFeatureNamesOut != "" {
		if *cpufeatures == "" {
			fmt.Fprintln(os.Stderr, "-cpufeatures is required with -cpu_feature_names_out")
			os.Exit(2)
		}
		if err := runCPUFeatureNames(*cpufeatures, *cpuFeatureNamesOut); err != nil {
			fmt.Fprintf(os.Stderr, "capflags: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *cpufeatures == "" || *vmxfeatures == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "-cpufeatures, -vmxfeatures, and -out are required")
		os.Exit(2)
	}
	if err := run(*cpufeatures, *vmxfeatures, *out); err != nil {
		fmt.Fprintf(os.Stderr, "capflags: %v\n", err)
		os.Exit(1)
	}
}

func runCPUFeatureNames(cpufeaturesPath, outPath string) error {
	file, err := os.Open(cpufeaturesPath)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	var out strings.Builder
	out.WriteString("/* cpu feature name array generated from cpufeatures.h */\n")
	out.WriteString("/* Do not change this code. */\n\n")
	out.WriteString("static const char *cpu_feature_names[(NCAPINTS+NBUGINTS)*32] = {\n")

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#define X86_FEATURE_") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if match := featureValueExprRE.FindStringSubmatch(line); match != nil {
					fmt.Fprintf(&out, "\t[%s] = \"%s\",\n", match[1], fields[1])
				}
			}
		} else if strings.HasPrefix(line, "#define X86_BUG_") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if match := featureValueExprRE.FindStringSubmatch(line); match != nil {
					fmt.Fprintf(&out, "\t[NCAPINTS*32+(%s)] = \"%s\",\n", match[1], fields[1])
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	out.WriteString("};\n")
	return os.WriteFile(outPath, []byte(out.String()), 0o644)
}

func run(cpufeaturesPath, vmxfeaturesPath, outPath string) error {
	capFlags, err := parseFlags(cpufeaturesPath, "X86_FEATURE_")
	if err != nil {
		return err
	}
	bugFlags, err := parseFlags(cpufeaturesPath, "X86_BUG_")
	if err != nil {
		return err
	}
	vmxFlags, err := parseFlags(vmxfeaturesPath, "VMX_FEATURE_")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	var out strings.Builder
	out.WriteString("#ifndef _ASM_X86_CPUFEATURES_H\n")
	out.WriteString("#include <asm/cpufeatures.h>\n")
	out.WriteString("#endif\n\n")
	writeArray(&out, "x86_cap_flags", "NCAPINTS*32", "X86_FEATURE_", "", capFlags)
	out.WriteByte('\n')
	writeArray(&out, "x86_bug_flags", "NBUGINTS*32", "X86_BUG_", "NCAPINTS*32", bugFlags)
	out.WriteByte('\n')
	out.WriteString("#ifdef CONFIG_X86_VMX_FEATURE_NAMES\n")
	out.WriteString("#ifndef _ASM_X86_VMXFEATURES_H\n")
	out.WriteString("#include <asm/vmxfeatures.h>\n")
	out.WriteString("#endif\n")
	writeArray(&out, "x86_vmx_flags", "NVMXINTS*32", "VMX_FEATURE_", "", vmxFlags)
	out.WriteString("#endif /* CONFIG_X86_VMX_FEATURE_NAMES */\n")
	return os.WriteFile(outPath, []byte(out.String()), 0o644)
}

func parseFlags(path, prefix string) ([]flagEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var out []flagEntry
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.ReplaceAll(scanner.Text(), "\t", " ")
		match := defineRE.FindStringSubmatch(line)
		if match == nil || !strings.HasPrefix(match[1], prefix) {
			continue
		}
		value := quotedCommentValue(match[2])
		if value == "" {
			continue
		}
		out = append(out, flagEntry{
			name:  strings.TrimPrefix(match[1], prefix),
			value: strings.ToLower(value),
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func quotedCommentValue(rest string) string {
	start := strings.Index(rest, "/*")
	end := strings.LastIndex(rest, "*/")
	if start < 0 || end < start {
		return ""
	}
	comment := rest[start+2 : end]
	first := strings.IndexByte(comment, '"')
	if first < 0 {
		return ""
	}
	comment = comment[first+1:]
	second := strings.IndexByte(comment, '"')
	if second < 0 {
		return ""
	}
	return comment[:second]
}

func writeArray(out *strings.Builder, name, size, prefix, postfix string, entries []flagEntry) {
	fmt.Fprintf(out, "const char * const %s[%s] = {\n", name, size)
	for _, entry := range entries {
		if postfix != "" {
			fmt.Fprintf(out, "\t[%s%s - %s]\t\t\t\t = \"%s\",\n", prefix, entry.name, postfix, entry.value)
		} else {
			fmt.Fprintf(out, "\t[%s%s]\t\t\t\t = \"%s\",\n", prefix, entry.name, entry.value)
		}
	}
	out.WriteString("};\n")
}

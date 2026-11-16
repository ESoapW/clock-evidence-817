// a817scan: single-host ISO 27001 A.8.17 readiness scan.
// Reads `chronyc tracking` and `chronyc sources` output from files or stdin
// and reports the evidence gaps an auditor will flag.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Tracking holds the fields of `chronyc tracking` we check in v0.
type Tracking struct {
	Stratum      int
	RefID        string
	SystemTime   string
	LeapStatus   string
	RootDispersion string
}

func parseTracking(lines []string) Tracking {
	t := Tracking{}
	for _, ln := range lines {
		k, v, ok := strings.Cut(ln, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "Stratum":
			t.Stratum, _ = strconv.Atoi(v)
		case "Reference ID":
			t.RefID = v
		case "System time":
			t.SystemTime = v
		case "Leap status":
			t.LeapStatus = v
		case "Root dispersion":
			t.RootDispersion = v
		}
	}
	return t
}

// CheckSources returns one finding per source line of `chronyc sources`:
// reach is octal in chrony output; 0 means the source is unreachable.
func CheckSources(lines []string) []string {
	var findings []string
	for _, ln := range lines {
		f := strings.Fields(ln)
		if len(f) < 7 || (f[0] != "^*" && f[0] != "^+" && f[0] != "^?" && f[0] != "^-" && f[0] != "^x") {
			continue
		}
		reach, err := strconv.ParseInt(f[6], 8, 64)
		if err == nil && reach == 0 {
			findings = append(findings, "source "+f[1]+" has reach 0 (unreachable)")
		}
	}
	return findings
}

func readLines(path string) []string {
	var src *os.File = os.Stdin
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "open:", err)
			os.Exit(2)
		}
		defer f.Close()
		src = f
	}
	var out []string
	sc := bufio.NewScanner(src)
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}

func main() {
	var trackFile, srcFile string
	if len(os.Args) > 1 {
		trackFile = os.Args[1]
	}
	if len(os.Args) > 2 {
		srcFile = os.Args[2]
	}
	t := parseTracking(readLines(trackFile))
	fmt.Println("A.8.17 readiness scan (v0)")
	fmt.Printf("  Stratum: %d  Reference: %s  Leap: %s\n", t.Stratum, t.RefID, t.LeapStatus)
	var gaps []string
	if t.Stratum == 0 || t.Stratum >= 16 {
		gaps = append(gaps, "stratum indicates UNSYNCED clock (auditor will flag)")
	}
	if t.LeapStatus != "" && t.LeapStatus != "Normal" {
		gaps = append(gaps, "leap status not Normal: "+t.LeapStatus)
	}
	if srcFile != "" {
		gaps = append(gaps, CheckSources(readLines(srcFile))...)
	}
	if len(gaps) == 0 {
		fmt.Println("  No v0 gaps found. Full evidence pack checks pending (see VALIDATION.md).")
	}
	for _, g := range gaps {
		fmt.Println("  GAP:", g)
	}
}

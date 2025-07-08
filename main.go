package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	BytesPerSector = 512
	DMIPath        = "/sys/firmware/dmi/tables/DMI"
)

const (
	_   = iota
	KiB = 1 << (10 * iota)
	MiB
	GiB
	TiB
	PiB
)

var safe = flag.Bool("safe", false, "mask serial numbers and MACs")

func mask(s string) string {
	if *safe && len(s) > 0 {
		return "***hidden***"
	}
	return s
}

func fmtSize(b uint64) string {
	for _, u := range []struct {
		div uint64
		suf string
	}{
		{PiB, "PB"},
		{TiB, "TB"},
		{GiB, "GB"},
		{MiB, "MB"},
		{KiB, "KB"},
	} {
		if b >= u.div {
			return fmt.Sprintf("%d %s", (b+u.div/2)/u.div, u.suf)
		}
	}
	return fmt.Sprintf("%d Bytes", b)
}

func dumpCPU() {
	data, _ := os.ReadFile("/proc/cpuinfo")
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "model name") {
			fmt.Printf("## CPU\n`%s`\n\n", strings.TrimSpace(strings.SplitN(l, ":", 2)[1]))
			return
		}
	}
}

func dumpMem() {
	data, _ := os.ReadFile("/proc/meminfo")
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "MemTotal") {
			fields := strings.Fields(l)
			n, _ := strconv.ParseUint(fields[1], 10, 64)
			fmt.Printf("## Arbeitsspeicher\n`Gesamt: %s`\n\n", fmtSize(n*KiB))
			return
		}
	}
}

// Ausgabe des Betriebssystems aus /etc/os-release
func dumpOS() {
	data, _ := os.ReadFile("/etc/os-release")
	name, version := "", ""
	for _, l := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(l, "NAME="):
			name = strings.Trim(l[len("NAME="):], "\"' ")
		case strings.HasPrefix(l, "VERSION="):
			version = strings.Trim(l[len("VERSION="):], "\"' ")
		}
	}
	fmt.Println("## OS")
	if name != "" && version != "" {
		fmt.Printf("`%s %s`\n\n", name, version)
	} else if name != "" {
		fmt.Printf("`%s`\n\n", name)
	}
}

func dumpSMBIOS() error {
	raw, err := os.ReadFile(DMIPath)
	if err != nil {
		return err
	}
	for i := 0; i < len(raw)-4; {
		typ, ln := raw[i], int(raw[i+1])
		if typ == 0 && ln >= 0x12 {
			// The SMBIOS Type-0 (BIOS Information) structure stores *string indices*,
			// each one byte long, **not** two-byte offsets. Using two bytes caused
			// huge values that blew past the slice and crashed. Treat them as
			// 1-byte indices exactly like we already do in dumpBaseboard().
			vendorIdx := raw[i+4]
			verIdx := raw[i+5]

			strs := strings.Split(string(raw[i+ln:]), "\x00")
			var vendor, version string
			if vendorIdx > 0 && int(vendorIdx-1) < len(strs) {
				vendor = mask(strs[vendorIdx-1])
			}
			if verIdx > 0 && int(verIdx-1) < len(strs) {
				version = strs[verIdx-1]
			}

			fmt.Printf("## BIOS\n`%s – %s`\n\n", vendor, version)
			break
		}
		i += ln
		for !(raw[i] == 0 && raw[i+1] == 0) {
			i++
		}
		i += 2
	}
	return nil
}

func dumpBaseboard() error {
	raw, err := os.ReadFile(DMIPath)
	if err != nil {
		return err
	}
	for i := 0; i < len(raw)-4; {
		typ, ln := raw[i], int(raw[i+1])
		if typ == 2 && ln >= 0x09 {
			manIdx := raw[i+4]
			proIdx := raw[i+5]
			verIdx := raw[i+6]
			serIdx := raw[i+7]
			strs := strings.Split(string(raw[i+ln:]), "\x00")
			man := strs[manIdx-1]
			pro := strs[proIdx-1]
			ver := strs[verIdx-1]
			ser := mask(strs[serIdx-1])
			fmt.Println("## Mainboard")
			fmt.Printf("`%s %s` – `%s`\n", man, pro, ver)
			fmt.Printf("`Serial: %s`\n\n", ser)
			return nil
		}
		i += ln
		for !(raw[i] == 0 && raw[i+1] == 0) {
			i++
		}
		i += 2
	}
	return fmt.Errorf("Typ-2-Record not found")
}

func dumpSSD() {
	ents, _ := os.ReadDir("/sys/block")
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), "sd") && !strings.HasPrefix(e.Name(), "nvme") {
			continue
		}
		model, _ := os.ReadFile(fmt.Sprintf("/sys/block/%s/device/model", e.Name()))
		sizeStr, _ := os.ReadFile(fmt.Sprintf("/sys/block/%s/size", e.Name()))
		secs, _ := strconv.ParseUint(strings.TrimSpace(string(sizeStr)), 10, 64)
		bytes := secs * BytesPerSector
		fmt.Println("## Massenspeicher")
		fmt.Printf("`%s` – `%s`\n\n", strings.TrimSpace(string(model)), fmtSize(bytes))
	}
}

func main() {
	flag.Parse()
	fmt.Printf("# System Report – %s – %s\n\n", os.Getenv("HOSTNAME"), time.Now().Format("2006-01-02"))
	dumpOS()
	dumpCPU()
	dumpMem()
	if err := dumpSMBIOS(); err == nil {
		// BIOS info printed inside dumpSMBIOS
	} else {
		fmt.Println("## BIOS\n`(permission denied)`")
	}
	if err := dumpBaseboard(); err == nil {
		// printed
	} else {
		fmt.Println("## Mainboard\n`(permission denied)`")
	}

	dumpSSD()
}

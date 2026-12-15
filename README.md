# hwreport – Markdown System Report

`hwreport` is a tiny Go utility that prints a Markdown summary of your hardware and OS – perfect for pasting straight into issue reports or feeding to an LLM for context.

---

## Quick start

```bash
git clone https://github.com/jhinrichsen/hwreport.git
cd hwreport

# Option 1: run immediately (needs Go tool-chain)
go run .             # or "go run main.go"
```

## Sample output

This report came from my laptop with the hostname set to `laptop` and masking enabled.

```bash
HOSTNAME=laptop go run . -safe
```

```markdown
# System Report – laptop – 2026-12-15

## OS
`Fedora Linux 44 (Workstation Edition)`

## CPU
`AMD Ryzen 7 7840HS w/ Radeon 780M Graphics`

## Arbeitsspeicher
`Gesamt: 31 GB`

## BIOS
`(permission denied)`
## Mainboard
`(permission denied)`
## Massenspeicher
`WD_BLACK SN770 1TB` – `932 GB`
```

## Install + capability (recommended)

A minimal `Makefile` builds, installs to the standard Go bin dir (`$HOME/go/bin`) and grants read permission on the DMI tables via Linux capabilities.

```bash
# Build & copy binary, _then_ grant cap_dac_read_search (needs sudo for setcap)
sudo make install
```

After that you can run the binary without sudo and still get BIOS / Mainboard info:

```bash
hwreport   # lives in $HOME/go/bin (add it to $PATH)
```

If your kernel requires the stronger capability, substitute:

```bash
sudo setcap cap_sys_admin+ep $(go env GOBIN)/hwreport
```

---

## What the capability does
* `cap_dac_read_search` → allows traversing sysfs/procfs even without root.
* `cap_sys_admin` → also bypasses the file read permission on some distros.

Without either capability (or sudo) `hwreport` will still run, but BIOS and baseboard sections are skipped.

---

## How I use it
The Markdown output is consumed by language-model prompts so the model has accurate context about my machine when generating answers or troubleshooting steps.

Feel free to adapt the report for your own LLM workflows.

---

## License
MIT

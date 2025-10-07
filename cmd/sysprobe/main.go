package main

import (
    "context"
    "encoding/json"
    "flag"
    "fmt"
    "os"
    "strings"
    "time"

    "sysprobe/internal/process"
    "sysprobe/internal/sysinfo"
    "sysprobe/internal/virt"
    "sysprobe/internal/devices"
    "sysprobe/internal/network"
    "sysprobe/internal/aggregate"
)

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func usage() {
    fmt.Fprintf(os.Stderr, "sysprobe commands:\n")
    fmt.Fprintf(os.Stderr, "  process list\n")
    fmt.Fprintf(os.Stderr, "  process kill --pid <pid>\n")
    fmt.Fprintf(os.Stderr, "  virt detect\n")
    fmt.Fprintf(os.Stderr, "  sys info\n")
    fmt.Fprintf(os.Stderr, "  devices usb|bluetooth|displays\n")
    fmt.Fprintf(os.Stderr, "  network adapters\n")
    fmt.Fprintf(os.Stderr, "  dump --output <file.json>\n")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	switch os.Args[1] {
	case "dump":
		fs := flag.NewFlagSet("dump", flag.ExitOnError)
		out := fs.String("output", "sysprobe_dump.json", "Output JSON file path")
		_ = fs.Parse(os.Args[2:])
		d, err := aggregate.CollectAll(ctx)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		f, err := os.Create(*out)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		if err := enc.Encode(d); err != nil { _ = f.Close(); fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		_ = f.Close()
		fmt.Println("wrote", *out)
	case "process":
		if len(os.Args) < 3 { usage(); os.Exit(2) }
		switch os.Args[2] {
		case "list":
			procs, err := process.List(ctx)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			printJSON(procs)
		case "kill":
			fs := flag.NewFlagSet("kill", flag.ExitOnError)
			pid := fs.Int("pid", 0, "PID to kill (with children)")
			_ = fs.Parse(os.Args[3:])
			if *pid <= 0 { fmt.Fprintln(os.Stderr, "--pid is required"); os.Exit(2) }
			if err := process.KillTree(ctx, int32(*pid)); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			fmt.Println("ok")
		default:
			usage(); os.Exit(2)
		}
	case "virt":
		if len(os.Args) < 3 { usage(); os.Exit(2) }
		switch os.Args[2] { case "detect":
			res, err := virt.Detect(ctx)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			printJSON(res)
		default: usage(); os.Exit(2) }
	case "sys":
		if len(os.Args) < 3 { usage(); os.Exit(2) }
		switch os.Args[2] { case "info":
			info, err := sysinfo.Info(ctx)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			printJSON(info)
		default: usage(); os.Exit(2) }
	case "devices":
		if len(os.Args) < 3 { usage(); os.Exit(2) }
		switch strings.ToLower(os.Args[2]) {
		case "usb":
			items, err := devices.ListUSB(ctx)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			printJSON(items)
		case "bluetooth":
			items, err := devices.ListBluetooth(ctx)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			printJSON(items)
		case "displays":
			items, err := devices.ListDisplays(ctx)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			printJSON(items)
		default:
			usage(); os.Exit(2)
		}
	case "network":
		if len(os.Args) < 3 { usage(); os.Exit(2) }
		switch os.Args[2] { case "adapters":
			items, err := network.Adapters(ctx)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			printJSON(items)
		default: usage(); os.Exit(2) }
	default:
		usage(); os.Exit(2)
	}
}

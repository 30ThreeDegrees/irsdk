// Command irsdkdump is a diagnostic tool for iRacing telemetry.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/30ThreeDegrees/irsdk"
	"github.com/30ThreeDegrees/irsdk/ibt"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "status":
		err = cmdStatus()
	case "headers":
		err = cmdHeaders()
	case "session":
		err = cmdSession()
	case "telemetry":
		err = cmdTelemetry()
	case "watch":
		err = cmdWatch()
	case "ibt":
		err = cmdIBT()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `Usage: irsdkdump <command>

Commands:
  status              Check if iRacing sim is running
  headers             Dump all variable headers
  session             Dump session info YAML (--raw for raw YAML)
  telemetry           Print all current variable values once
  watch <var1,var2>   Stream specific variables at tick rate
  ibt <file>          Dump .ibt file info`)
}

func cmdStatus() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	running := irsdk.IsSimRunning(ctx)
	if running {
		fmt.Println("iRacing is running")
	} else {
		fmt.Println("iRacing is not running")
	}
	return nil
}

func cmdHeaders() error {
	conn, err := irsdk.Open()
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Printf("%-32s %-8s %-6s %-64s %s\n", "Name", "Type", "Count", "Description", "Unit")
	fmt.Println(strings.Repeat("-", 130))
	for _, vh := range conn.VarHeaders() {
		name := trimNull(vh.Name[:])
		desc := trimNull(vh.Desc[:])
		unit := trimNull(vh.Unit[:])
		fmt.Printf("%-32s %-8s %-6d %-64s %s\n", name, vh.Type, vh.Count, desc, unit)
	}
	return nil
}

func cmdSession() error {
	conn, err := irsdk.Open()
	if err != nil {
		return err
	}
	defer conn.Close()

	if !conn.NextTick() {
		return fmt.Errorf("no data received")
	}

	raw := len(os.Args) > 2 && os.Args[2] == "--raw"
	if raw {
		fmt.Println(conn.SessionInfoRaw())
		return nil
	}

	si, err := conn.SessionInfo()
	if err != nil {
		return fmt.Errorf("parsing session info: %w", err)
	}
	fmt.Printf("Track: %s (%s)\n", si.WeekendInfo.TrackName, si.WeekendInfo.TrackConfigName)
	fmt.Printf("Series: %d  Session: %d\n", si.WeekendInfo.SeriesID, si.WeekendInfo.SessionID)
	fmt.Printf("Drivers: %d\n", len(si.DriverInfo.Drivers))
	for _, d := range si.DriverInfo.Drivers {
		fmt.Printf("  #%-3s %-24s iR:%d %s\n", d.CarNumber, d.UserName, d.IRating, d.LicString)
	}
	return nil
}

func cmdTelemetry() error {
	conn, err := irsdk.Open()
	if err != nil {
		return err
	}
	defer conn.Close()

	if !conn.NextTick() {
		return fmt.Errorf("no data received")
	}

	for _, name := range conn.VarNames() {
		val, err := conn.GetValue(name)
		if err != nil {
			fmt.Printf("%-32s ERROR: %v\n", name, err)
			continue
		}
		fmt.Printf("%-32s %v\n", name, val)
	}
	return nil
}

func cmdWatch() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("usage: irsdkdump watch <var1,var2,...>")
	}
	vars := strings.Split(os.Args[2], ",")

	conn, err := irsdk.Open()
	if err != nil {
		return err
	}
	defer conn.Close()

	for conn.NextTick() {
		parts := make([]string, len(vars))
		for i, name := range vars {
			val, err := conn.GetValue(name)
			if err != nil {
				parts[i] = fmt.Sprintf("%s=ERR", name)
			} else {
				parts[i] = fmt.Sprintf("%s=%v", name, val)
			}
		}
		fmt.Println(strings.Join(parts, "  "))
	}
	return nil
}

func cmdIBT() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("usage: irsdkdump ibt <file.ibt>")
	}

	f, err := os.Open(os.Args[2])
	if err != nil {
		return err
	}
	defer f.Close()

	reader, err := ibt.Open(f)
	if err != nil {
		return err
	}

	hdr := reader.Header()
	sub := reader.SubHeader()

	fmt.Println("=== Header ===")
	fmt.Printf("Version: %d  TickRate: %d  NumVars: %d  BufLen: %d\n",
		hdr.Version, hdr.TickRate, hdr.NumVars, hdr.BufLen)

	fmt.Println("\n=== Sub-Header ===")
	fmt.Printf("Start: %s  Laps: %d  Samples: %d\n",
		sub.StartTime().Format(time.RFC3339), sub.SessionLapCount, sub.SessionRecordCount)

	fmt.Println("\n=== Variables ===")
	fmt.Printf("%-32s %-8s %-6s %s\n", "Name", "Type", "Count", "Unit")
	fmt.Println(strings.Repeat("-", 70))
	for _, vh := range reader.VarHeaders() {
		name := trimNull(vh.Name[:])
		unit := trimNull(vh.Unit[:])
		fmt.Printf("%-32s %-8s %-6d %s\n", name, vh.Type, vh.Count, unit)
	}

	fmt.Printf("\nTotal samples: %d\n", reader.NumSamples())
	return nil
}

func trimNull(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

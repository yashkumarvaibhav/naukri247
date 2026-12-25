package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func runHiddenTech(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	fs := flag.NewFlagSet("hidden-tech", flag.ContinueOnError)
	var path string
	switch args[0] {
	case "preview":
		fs.StringVar(&path, "out", "naukri247-hidden-tech.json", "new JSON file for eligible jobs")
	case "status", "on", "off":
	default:
		usage()
		return 2
	}
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 {
		usage()
		return 2
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer st.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	switch args[0] {
	case "preview":
		var picks []store.HiddenTechPick
		picks, err = st.PreviewHiddenTech(ctx)
		if err == nil {
			err = writeHiddenTechPreview(path, picks)
		}
	case "status":
		var enabled bool
		enabled, err = st.HiddenTechEnabled(ctx)
		if err == nil {
			fmt.Printf("hidden-tech enabled=%t\n", enabled)
		}
	default:
		err = st.SetHiddenTech(ctx, args[0] == "on")
		if err == nil {
			fmt.Printf("hidden-tech enabled=%t\n", args[0] == "on")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hidden-tech:", err)
		return 1
	}
	return 0
}

func writeHiddenTechPreview(path string, picks []store.HiddenTechPick) error {
	roles, fields := map[string]int{}, map[string]int{}
	for _, p := range picks {
		for _, r := range p.Roles {
			roles[r]++
		}
		for _, f := range p.Fields {
			fields[f]++
		}
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600) // #nosec G304 G122 -- operator-selected new file
	if err != nil {
		return err
	}
	err = json.NewEncoder(file).Encode(picks)
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
		return err
	}
	fmt.Printf("hidden-tech eligible=%d roles=%v fields=%v file=%s\n", len(picks), roles, fields, path)
	return nil
}

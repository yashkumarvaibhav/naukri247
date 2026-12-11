package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func writeReclassifyManifests(path string, manifests []store.HoldManifest, out io.Writer) (err error) {
	var created []string
	defer func() {
		if err != nil {
			for _, file := range created {
				_ = os.Remove(file)
			}
		}
	}()
	for i, manifest := range manifests {
		file := path
		if i > 0 {
			file = fmt.Sprintf("%s.%03d.json", path, i+1)
		}
		f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- operator's --manifest-out path
		if err != nil {
			return err
		}
		created = append(created, file)
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		writeErr := enc.Encode(manifest)
		closeErr := f.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	for i, file := range created {
		fmt.Fprintf(out, "manifest=%q jobs=%d\n", file, len(manifests[i].Jobs))
	}
	return nil
}

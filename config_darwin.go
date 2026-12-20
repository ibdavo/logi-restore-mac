package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const prefs = "Library/Preferences/com.logi.optionsplus.plist"

var portable = []string{destination + "/cc_config.json", destination + "/config.json", prefs, destination + "/" + cross, destination + "/" + flow}

func (r *run) loadExtras(z *zip.Reader) error {
	r.extra = nil
	if len(z.File) == 1 {
		return nil
	}
	if len(z.File) != 4 && len(z.File) != 6 {
		return errors.New("unexpected configuration set")
	}
	for i, path := range portable[:len(z.File)-1] {
		entry := z.File[i+1]
		if entry.Name != "User/"+path || !entry.Mode().IsRegular() || entry.UncompressedSize64 > 65536 {
			return errors.New("unexpected config path, type or size")
		}
		f, e := entry.Open()
		if e != nil {
			return e
		}
		b, e := io.ReadAll(io.LimitReader(f, 65537))
		f.Close()
		if e != nil || len(b) > 65536 || bytes.Contains(b, []byte("/Users/")) {
			return fmt.Errorf("invalid or nonportable %s", path)
		}
		if path == destination+"/"+cross {
			if string(b) != "null" {
				return errors.New("unexpected device placeholder")
			}
		} else if path == destination+"/"+flow {
			if string(b) != template {
				return errors.New("invalid Flow template")
			}
		} else if path == prefs {
			cmd := execPlist(b)
			if cmd != nil {
				return cmd
			}
		} else {
			var settings map[string]json.RawMessage
			if json.Unmarshal(b, &settings) != nil || len(settings) == 0 {
				return fmt.Errorf("invalid JSON %s", path)
			}
		}
		r.Printf("validated %q bytes=%d sha256=%s", entry.Name, len(b), hash(b))
		r.extra = append(r.extra, b)
	}
	return nil
}
func execPlist(b []byte) error {
	dir, e := os.MkdirTemp("", "check-plist-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	name := filepath.Join(dir, "config.plist")
	if e = os.WriteFile(name, b, 0600); e != nil {
		return e
	}
	_, e = command("/usr/bin/plutil", "-lint", name)
	return e
}
func (r *run) diagnostics() {
	for _, p := range []string{"permissions.json", "macros.db", "privacy_settings.db",
		"/Library/Application Support/Logi/LogiOptionsPlus/current.json",
		"/Library/Application Support/Logi/LogiOptionsPlus/installation.json",
		"/Library/Application Support/Logi/LogiOptionsPlus/devices.json",
		"/Library/Application Support/Logitech.localized/LogiOptionsPlus/app_permissions.json",
		"/Library/Application Support/Logitech.localized/LogiOptionsPlus/card_presets/card_presets_osx.json"} {
		if !filepath.IsAbs(p) {
			p = filepath.Join(r.home, destination, p)
		}
		fi, e := os.Lstat(p)
		switch {
		case errors.Is(e, os.ErrNotExist):
			r.Printf("REPORT ONLY absent %q (may be optional or version-specific)", p)
			r.absent++
		case e != nil || !fi.Mode().IsRegular():
			r.Printf("REPORT ONLY inaccessible or unexpected %q error=%v", p, e)
		default:
			r.Printf("REPORT ONLY present %q", p)
		}
	}
}
func (r *run) process(data []byte, ready bool) error {
	var failures []error
	paths := append([]string{destination + "/" + db}, portable...)
	for i, b := range append([][]byte{data}, r.extra...) {
		path := paths[i]
		r.rows[i] = "Review"
		beforeVerified, beforeSkipped, beforeDiff := r.verified, r.skipped, r.different
		if path == destination+"/"+flow {
			rendered, err := r.flowData(b)
			if err != nil {
				r.Printf("REVIEW Flow skipped %v", err)
				failures = append(failures, err)
				continue
			}
			b = rendered
			r.Printf("ADAPT Flow using destination LocalHostName sha256=%s", hash(b))
		}
		r.Printf("MAP User/%s -> %q", path, filepath.Join(r.home, path))
		if e := r.copyOne(b, ready, filepath.Dir(path), filepath.Base(path)); e != nil {
			r.Printf("REVIEW %s: %v", path, e)
			failures = append(failures, fmt.Errorf("%s: %w", path, e))
		} else {
			switch {
			case r.verified > beforeVerified:
				r.rows[i] = "Copied and verified"
			case r.different > beforeDiff:
				r.rows[i] = "Different, preserved"
			case r.skipped > beforeSkipped:
				r.rows[i] = "Present"
			default:
				r.rows[i] = "Missing"
			}
		}
	}
	return errors.Join(failures...)
}
func defaultArchive() string {
	exe, e := os.Executable()
	if e != nil {
		return "Logi-Config.zip"
	}
	return filepath.Join(filepath.Dir(exe), "Logi-Config.zip")
}
func defaultHash(src string) string {
	b, e := readFile(filepath.Join(filepath.Dir(src), "archive.sha256"))
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func (r *run) sidecars(root *os.Root, name string) error {
	if name != db {
		return nil
	}
	return r.checkSidecars(root)
}
func (r *run) entry(dir, name string) string {
	if name == db {
		return db
	}
	return "User/" + dir + "/" + name
}

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const cross = "CrossSupportedDevices.json"
const flow = "flow/config.xml"
const template = `<config hostId = "{{LOCAL_HOST}}.local"/>`

func renderFlow(host string) ([]byte, error) {
	if !regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`).MatchString(host) {
		return nil, errors.New("invalid LocalHostName, leaving Flow for local setup")
	}
	return []byte(strings.Replace(template, "{{LOCAL_HOST}}", host, 1)), nil
}

func manifestPath(home, path string) string {
	if filepath.Clean(path) != path {
		return ""
	}
	if strings.HasPrefix(path, "/Users/") && strings.HasSuffix(path, "/"+destination+"/"+cross) {
		return filepath.Join(home, destination, cross)
	}
	for _, prefix := range []string{"/Applications/logioptionsplus.app/", "/Applications/Utilities/Logi Options+ Driver Installer.bundle/", "/Library/Application Support/Logitech.localized/LogiOptionsPlus/", "/Library/Application Support/Logi/LogiOptionsPlus/"} {
		if strings.HasPrefix(path, prefix) {
			return path
		}
	}
	return ""
}

// Treat the installed manifest only as diagnostic evidence. It never supplies write paths.
func (r *run) auditInstallation() {
	b, e := readFile("/Library/Application Support/Logi/LogiOptionsPlus/installation.json")
	if e != nil {
		r.Printf("MANIFEST unavailable %v", e)
		return
	}
	var m struct{ Files []struct{ Path string } }
	if json.Unmarshal(b, &m) != nil || len(m.Files) == 0 || len(m.Files) > 10000 {
		r.Print("MANIFEST unsupported file list")
		return
	}
	checked, absent, unknown := 0, 0, 0
	for _, item := range m.Files {
		p := manifestPath(r.home, item.Path)
		if p == "" {
			continue
		}
		checked++
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			absent++
			r.Printf("MANIFEST absent %q", p)
		} else if err != nil {
			unknown++
			r.Printf("MANIFEST inaccessible %q error=%v", p, err)
		}
	}
	r.checked = checked
	r.manifestGaps = absent
	r.unreadable = unknown
	r.Printf("MANIFEST before repair checked=%d absent=%d inaccessible=%d. Presence only. Ask IT to review missing installed resources.", checked, absent, unknown)
}
func (r *run) flowData(b []byte) ([]byte, error) {
	if string(b) != template {
		return nil, fmt.Errorf("unexpected Flow template")
	}
	host, e := command("/usr/sbin/scutil", "--get", "LocalHostName")
	if e != nil {
		return nil, e
	}
	return renderFlow(host)
}

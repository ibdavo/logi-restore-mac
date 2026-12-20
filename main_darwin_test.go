package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) (*run, string) {
	t.Helper()
	r := &run{Logger: log.New(io.Discard, "", 0), home: t.TempDir(), idle: func() error { return nil }}
	return r, filepath.Join(r.home, destination, db)
}
func write(t *testing.T, path string, b []byte) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, b, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestRestore(t *testing.T) {
	r, path := fixture(t)
	data := []byte("test")
	if e := r.process(data, true); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Dir(path)); !os.IsNotExist(e) {
		t.Fatal("preview changed destination")
	}
	r.apply = true
	if e := r.process(data, false); e == nil {
		t.Fatal("missing software allowed")
	}
	for range 2 {
		if e := r.process(data, true); e != nil {
			t.Fatal(e)
		}
	}
	if r.copied != 1 || r.verified != 1 || r.skipped != 1 {
		t.Fatal("incorrect counts")
	}
	if e := r.process([]byte("different"), true); e != nil || r.different != 1 {
		t.Fatal("expected conflict")
	}
	b, e := os.ReadFile(path)
	if e != nil || !bytes.Equal(b, data) {
		t.Fatal("changed original")
	}
	info, e := os.Stat(path)
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("unsafe permissions")
	}
}
func TestGuardrails(t *testing.T) {
	for _, kind := range []string{"-wal", "-shm", "-journal", "link", "restart", "race"} {
		t.Run(kind, func(t *testing.T) {
			r, path := fixture(t)
			r.apply = true
			if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
				t.Fatal(e)
			}
			switch kind {
			case "link":
				if e := os.Symlink(filepath.Join(t.TempDir(), "absent"), path); e != nil {
					t.Fatal(e)
				}
			case "race", "restart":
				calls := 0
				r.idle = func() error {
					calls++
					if calls == 2 {
						if kind == "restart" {
							return errors.New("busy")
						}
						write(t, path, []byte("other"))
					}
					return nil
				}
			default:
				write(t, path+kind, nil)
			}
			if e := r.process([]byte("new"), true); e == nil || r.copied != 0 {
				t.Fatal("unsafe copy")
			}
			if kind == "race" {
				b, _ := os.ReadFile(path)
				if string(b) != "other" {
					t.Fatal("overwritten")
				}
			}
			files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".logi-*"))
			if len(files) > 0 {
				t.Fatal("staging file left")
			}
		})
	}
}
func TestArchive(t *testing.T) {
	r, _ := fixture(t)
	p := filepath.Join(t.TempDir(), db)
	_, e := command("/usr/bin/sqlite3", "-init", "/dev/null", p, `CREATE TABLE data(file BLOB); INSERT INTO data VALUES('{"profile_keys":["test"]}');`)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{db, "../settings.db", "invalid", "extra"} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		entry := name
		if name == "invalid" || name == "extra" {
			entry = db
		}
		w, e := z.Create(entry)
		if e != nil {
			t.Fatal(e)
		}
		if name == "invalid" {
			w.Write([]byte("bad"))
		} else {
			w.Write(b)
		}
		if name == "extra" {
			z.Create("junk")
		}
		if e = z.Close(); e != nil {
			t.Fatal(e)
		}
		r.source = filepath.Join(t.TempDir(), "backup.zip")
		write(t, r.source, buf.Bytes())
		r.digest = hash(buf.Bytes())
		data, err := r.backup()
		if name == db {
			if err != nil || !bytes.Equal(data, b) {
				t.Fatal(err)
			}
		} else if err == nil {
			t.Fatal("invalid input accepted", name)
		}
		r.digest = "wrong"
		if _, err = r.backup(); err == nil {
			t.Fatal("incorrect hash accepted")
		}
	}
}
func TestPrivateBackup(t *testing.T) {
	path := os.Getenv("LOGI_TEST_ARCHIVE")
	if path == "" {
		path = "Logi-Config.zip"
	}
	r, _ := fixture(t)
	r.source = path
	r.digest = os.Getenv("LOGI_TEST_SHA256")
	if os.Getenv("LOGI_TEST_ARCHIVE") == "" {
		r.digest = defaultHash(path)
	}
	b, e := r.backup()
	if e != nil {
		t.Fatal(e)
	}
	r.apply = true
	for range 2 {
		if e = r.process(b, true); e != nil {
			t.Fatal(e)
		}
	}
	if r.copied != 6 || r.skipped != 6 || r.verified != 6 {
		t.Fatal("unexpected totals")
	}
}
func TestDifferentMac(t *testing.T) {
	r, _ := fixture(t)
	r.home = filepath.Join(r.home, "Work User")
	target := filepath.Join(r.home, destination, "config.json")
	write(t, target, []byte("work"))
	r.extra = [][]byte{[]byte("cc"), []byte("personal"), []byte("plist")}
	if e := r.process([]byte("db"), true); e != nil || r.gaps != 3 || r.copied != 0 {
		t.Fatal(e, r.gaps)
	}
	r.apply = true
	if e := r.process([]byte("db"), true); e != nil || r.copied != 3 || r.verified != 3 {
		t.Fatal(e, r.copied)
	}
	for path, want := range map[string]string{prefs: "plist", destination + "/config.json": "work", destination + "/cc_config.json": "cc", destination + "/settings.db": "db"} {
		b, e := os.ReadFile(filepath.Join(r.home, path))
		if e != nil || string(b) != want {
			t.Fatal(path, e)
		}
	}
}

func TestMachineMapping(t *testing.T) {
	b, e := renderFlow("Work-Mac-2")
	if e != nil || string(b) != `<config hostId = "Work-Mac-2.local"/>` {
		t.Fatal(e)
	}
	for _, host := range []string{"", "a.local", "bad/name", `a"b`} {
		if _, e := renderFlow(host); e == nil {
			t.Fatal(host)
		}
	}
	if manifestPath("/Volumes/Teams/New User", "/Users/old/"+destination+"/"+cross) != "/Volumes/Teams/New User/"+destination+"/"+cross {
		t.Fatal("home mapping")
	}
	for _, path := range []string{"/etc/config", "/Applications/logioptionsplus.app/../../etc/config"} {
		if manifestPath("/Users/work", path) != "" {
			t.Fatal("unexpected path")
		}
	}
}

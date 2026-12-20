package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

const db = "settings.db"
const destination = "Library/Application Support/LogiOptionsPlus"
const agent = "/Library/Application Support/Logitech.localized/LogiOptionsPlus/logioptionsplus_agent.app/Contents/"
const limit = 32 << 20

var components = []string{
	"/Applications/logioptionsplus.app/Contents/MacOS/logioptionsplus",
	agent + "MacOS/logioptionsplus_agent",
	agent + "Frameworks/logioptionsplus_updater.app/Contents/MacOS/logioptionsplus_updater",
	"/Library/LaunchAgents/com.logi.optionsplus.plist",
	"/Library/LaunchDaemons/com.logi.optionsplus.updater.plist",
}

type audit struct {
	file *os.File
	err  error
}

func (a *audit) Write(p []byte) (int, error) {
	if a.err == nil {
		_, a.err = a.file.Write(p)
	}
	return os.Stdout.Write(p)
}

func (a *audit) flush() error {
	if a == nil {
		return nil
	}
	return errors.Join(a.err, a.file.Sync())
}

type run struct {
	exitCode                          int
	rows                              [6]string
	checked, manifestGaps, unreadable int
	available                         bool
	busy                              bool
	report                            string
	published                         []string
	extra                             [][]byte
	absent, gaps, different           int
	audit                             *audit
	*log.Logger
	home, source, digest               string
	apply                              bool
	missing, copied, verified, skipped int
	idle                               func() error
}

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func command(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, name, args...).Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return strings.TrimSpace(string(out)), e
}
func idle() error {
	out, e := command("/bin/ps", "-axo", "comm=")
	if e != nil {
		return e
	}
	for _, line := range strings.Split(out, "\n") {
		name := strings.ToLower(filepath.Base(line))
		if strings.HasPrefix(name, "logioptionsplus") && !strings.Contains(name, "updater") {
			return errors.New("Options+ or its agent is running. Quit both and retry. If managed, contact IT")
		}
	}
	return nil
}
func readFile(path string) ([]byte, error) {
	info, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("unsafe or oversized file %q", path)
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) != info.Size() {
		return nil, errors.New("file size changed during read")
	}
	return b, nil
}
func (r *run) backup() ([]byte, error) {
	b, e := readFile(r.source)
	if e != nil {
		return nil, e
	}
	r.Printf("archive=%q bytes=%d sha256=%s", r.source, len(b), hash(b))
	if hash(b) != r.digest {
		return nil, errors.New("archive checksum mismatch. Use the trusted original ZIP and checksum")
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		return nil, e
	}
	if err := r.loadExtras(z); err != nil {
		return nil, err
	}
	if len(z.File) == 0 || z.File[0].Name != db || !z.File[0].Mode().IsRegular() || z.File[0].UncompressedSize64 > limit {
		return nil, errors.New("expected only a regular settings.db up to 32 MiB")
	}
	f, e := z.File[0].Open()
	if e != nil {
		return nil, e
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, e
	}
	if len(data) < 100 || len(data) > limit || !bytes.HasPrefix(data, []byte("SQLite format 3\x00")) {
		return nil, errors.New("invalid SQLite header or size")
	}
	dir, e := os.MkdirTemp("", "logi-check-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, db)
	if e = os.WriteFile(path, data, 0600); e != nil {
		return nil, e
	}
	result, e := command("/usr/bin/sqlite3", "-init", "/dev/null", "-readonly", path, "PRAGMA trusted_schema=OFF; PRAGMA integrity_check; SELECT count(*) FROM data WHERE json_valid(CAST(file AS TEXT)) AND json_type(CAST(file AS TEXT),'$.profile_keys')='array';")
	if e != nil || result != "ok\n1" {
		return nil, fmt.Errorf("SQLite integrity or Options+ profile check failed (sqlite3 result %v)", e)
	}
	r.Printf("validated %s bytes=%d sha256=%s SQLite integrity=ok", db, len(data), hash(data))
	return data, nil
}
func (r *run) inventory() bool {
	ready := true
	for i, path := range components {
		info, e := os.Lstat(path)
		if e != nil || !info.Mode().IsRegular() || (i < 3 && info.Mode()&0111 == 0) {
			r.Printf("UNAVAILABLE %q (missing, inaccessible or unexpected type/mode, error=%v). No installer in backup. Ask IT to verify installation.", path, e)
			r.missing++
			if i < 2 {
				ready = false
			}
		} else {
			r.Printf("FOUND %q bytes=%d", path, info.Size())
		}
	}
	return ready
}
func (r *run) checkSidecars(root *os.Root) error {
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		_, e := root.Lstat(db + suffix)
		if e == nil {
			return fmt.Errorf("found %s%s. Preserve database family and ask IT to review", db, suffix)
		}
		if !errors.Is(e, os.ErrNotExist) {
			return e
		}
		r.Printf("absent %s%s", db, suffix)
	}
	return nil
}
func (r *run) copyOne(data []byte, ready bool, destination, name string) error {
	path := filepath.Join(r.home, destination)
	r.Printf("destination=%q", filepath.Join(path, name))
	parent, e := os.OpenRoot(r.home)
	if e != nil {
		return e
	}
	defer parent.Close()
	for _, part := range strings.Split(destination, "/") {
		info, err := parent.Lstat(part)
		if errors.Is(err, os.ErrNotExist) {
			if !r.apply {
				r.gaps++
				r.Printf("PLAN create missing directories and copy %s if prerequisites pass", name)
				return nil
			}
			if !ready {
				return errors.New("app or agent unavailable. Contact IT")
			}
			if err = r.idle(); err != nil {
				return err
			}
			if err = parent.Mkdir(part, 0700); err != nil {
				return err
			}
			r.Printf("CREATED directory %q", filepath.Join(parent.Name(), part))
		} else if err != nil {
			return err
		} else if !info.IsDir() {
			return fmt.Errorf("refusing link or non-directory %q", part)
		}
		parent, err = parent.OpenRoot(part)
		if err != nil {
			return err
		}
		defer parent.Close()
	}
	root := parent
	info, e := root.Lstat(name)
	if e == nil {
		r.skipped++
		if !info.Mode().IsRegular() {
			return errors.New("refusing non-regular destination")
		}
		current, err := readFile(filepath.Join(path, name))
		if err != nil {
			return err
		}
		r.Printf("SKIP existing %s bytes=%d sha256=%s. Main file comparison excludes live journal changes.", name, len(current), hash(current))
		if !bytes.Equal(current, data) {
			r.different++
			r.Print("DIFFERENT preserved unchanged")
			return nil
		}
		r.Print("main file matches. Nothing copied")
		return nil
	}
	if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	r.gaps++
	r.Printf("MISSING %s", name)
	if e = r.sidecars(root, name); e != nil {
		return e
	}
	if !r.apply {
		r.Printf("PLAN copy %s after prerequisites pass", name)
		return nil
	}
	if !ready {
		return errors.New("app or agent unavailable. Contact IT")
	}
	if e = r.idle(); e != nil {
		return e
	}
	stage := ".logi-restore-" + fmt.Sprint(time.Now().UnixNano())
	f, e := root.OpenFile(stage, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	r.Printf("STAGE %q", stage)
	defer func() {
		if err := root.Remove(stage); err != nil {
			r.Printf("WARNING temporary file cleanup failed %v", err)
		}
	}()
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if e = r.idle(); e != nil {
		return e
	}
	if e = r.sidecars(root, name); e != nil {
		return e
	}
	if e = r.audit.flush(); e != nil {
		return fmt.Errorf("audit log unavailable before publication: %w", e)
	}
	if e = root.Link(stage, name); e != nil {
		return fmt.Errorf("exclusive publish failed: %w", e)
	}
	r.copied++
	r.published = append(r.published, filepath.Join(path, name))
	r.Printf("COPIED %q -> %q bytes=%d", r.source+"!/"+r.entry(destination, name), filepath.Join(path, name), len(data))
	saved, e := readFile(filepath.Join(path, name))
	if e != nil {
		return e
	}
	if !bytes.Equal(saved, data) {
		return errors.New("verification failed after copy. Preserve destination for review")
	}
	r.verified++
	r.Printf("VERIFIED sha256=%s. Reopen Options+ and test your devices", hash(saved))
	return nil
}
func (r *run) execute() error {
	ready := r.inventory()
	r.available = ready
	r.diagnostics()
	r.auditInstallation()
	if !r.apply {
		if e := r.idle(); e != nil {
			r.busy = true
			r.Printf("apply readiness warning: %v", e)
		}
	}
	data, e := r.backup()
	if e != nil {
		return e
	}
	return r.process(data, ready)
}
func start() int {
	gui := flag.Bool("gui", false, "open native Mac window")
	apply := flag.Bool("apply", false, "copy missing settings after checks")
	src := flag.String("zip", defaultArchive(), "trusted backup path")
	digest := flag.String("sha256", "", "trusted archive SHA-256 (defaults to adjacent archive.sha256)")
	flag.Parse()
	if *digest == "" {
		*digest = defaultHash(*src)
	}
	if os.Geteuid() == 0 || flag.NArg() != 0 || len(*digest) != 64 {
		fmt.Fprintln(os.Stderr, "Run as your normal user from the extracted package with archive.sha256 next to the ZIP.")
		flag.Usage()
		return 2
	}
	u, e := user.Current()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 1
	}
	path, e := filepath.Abs(*src)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 1
	}
	if *gui {
		if *apply {
			fmt.Fprintln(os.Stderr, "Use Repair inside the window")
			return 2
		}
		return window(u.HomeDir, path, *digest)
	}
	return perform(&run{home: u.HomeDir, source: path, digest: strings.ToLower(*digest), apply: *apply, idle: idle})
}
func perform(r *run) int {
	f, e := os.CreateTemp(".", "Logi-restore-*.log")
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 1
	}
	name, _ := filepath.Abs(f.Name())
	a := &audit{file: f}
	logger := log.New(a, "", log.Ldate|log.Ltime|log.LUTC)
	r.Logger = logger
	r.report = name
	r.audit = a
	mode := "PREVIEW"
	if r.apply {
		mode = "APPLY"
	}
	r.Printf("Logi restore v1 %s UTC log=%q", mode, name)
	status := 0
	if e = r.execute(); e != nil {
		r.Printf("STOP %v", e)
		status = 1
	} else if r.missing > 0 {
		status = 3
	}
	for _, p := range r.published {
		r.Printf("RESULT copied %q", p)
	}
	r.Printf("SUMMARY mode=%s copied=%d verified=%d skipped=%d initially_missing_config=%d different_preserved=%d report_only_absent=%d unavailable_components=%d moved=0 overwritten=0 exit=%d log=%q", mode, r.copied, r.verified, r.skipped, r.gaps, r.different, r.absent, r.missing, status, name)
	if err := errors.Join(a.flush(), f.Close()); err != nil {
		fmt.Fprintln(os.Stderr, "Log flush failed", err)
		return 1
	}
	return status
}
func main() { os.Exit(start()) }

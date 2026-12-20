package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// AppKit must be initialized on the process's original thread.
func init() { runtime.LockOSThread() }

type id = objc.ID
type rect struct{ X, Y, W, H float64 }

var sel = objc.RegisterName

func cls(name string) id                       { return id(objc.GetClass(name)) }
func send(o id, method string, args ...any) id { return o.Send(sel(method), args...) }
func str(s string) id                          { return send(cls("NSString"), "stringWithUTF8String:", s) }
func label(o id, s, color string) {
	send(o, "setStringValue:", str(s))
	send(o, "setTextColor:", send(cls("NSColor"), color+"Color"))
}
func enabled(o id, b bool) { send(o, "setEnabled:", b) }
func (r *run) canRepair(code int) bool {
	return !r.apply && r.available && !r.busy && r.gaps > 0 && (code == 0 || code == 3)
}
func exportLog(src, dir string) (string, error) {
	b, e := readFile(src)
	if e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, "Logi-report-*.txt")
	if e != nil {
		return "", e
	}
	_, e = f.Write(b)
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}

type outcome struct {
	r    *run
	code int
}
type panel struct {
	exitButton                           id
	exitRequested                        bool
	home, src, digest                    string
	win, summary, details, help, logName id
	rows                                 [6]id
	buttons                              [5]id
	last                                 *run
	pending                              chan outcome
	mode                                 string
}

func (p *panel) start(mode string) {
	if p.pending != nil || p.exitRequested {
		return
	}
	r := &run{home: p.home, source: p.src, digest: strings.ToLower(p.digest), idle: idle, apply: mode == "Repair"}
	if r.apply {
		if p.last == nil || !p.last.canRepair(p.code()) {
			return
		}
		alert := send(cls("NSAlert"), "new")
		send(alert, "setMessageText:", str("Restore missing configuration files?"))
		send(alert, "setInformativeText:", str(fmt.Sprintf("The last scan found %d missing files. Repair will recheck all six paths. Existing files stay untouched. Keep Options+ and its agent closed.", p.last.gaps)))
		send(alert, "addButtonWithTitle:", str("Cancel"))
		send(alert, "addButtonWithTitle:", str("Repair"))
		answer := send(alert, "runModal")
		send(alert, "release")
		if answer != 1001 {
			return
		}
	}
	p.mode = mode
	for _, b := range p.buttons {
		enabled(b, false)
	}
	label(p.summary, mode+" in progress…", "label")
	label(p.details, "Checking the backup and local installation…", "secondaryLabel")
	label(p.help, "Exit will wait for this operation to finish.", "secondaryLabel")
	label(p.logName, "", "secondaryLabel")
	for _, o := range p.rows {
		label(o, "Checking…", "secondaryLabel")
	}
	ch := make(chan outcome, 1)
	p.pending = ch
	go func() { code := perform(r); ch <- outcome{r, code} }()
}
func (p *panel) code() int {
	if p.last == nil {
		return 1
	}
	return p.last.exitCode
}
func (p *panel) tick() {
	select {
	case result := <-p.pending:
		p.pending = nil
		if p.finishExit(result) {
			terminateApp()
			return
		}
		enabled(p.exitButton, true)
		r := result.r
		p.last = r
		r.exitCode = result.code
		for i, b := range p.buttons {
			enabled(b, i < 3 || r.report != "")
		}
		enabled(p.buttons[1], r.canRepair(result.code))
		for i, s := range r.rows {
			c := "systemGreen"
			switch s {
			case "":
				s = "Unchecked"
				c = "secondaryLabel"
			case "Review", "Missing":
				c = "systemRed"
			case "Different, preserved":
				c = "systemOrange"
			}
			label(p.rows[i], s, c)
		}
		summary := fmt.Sprintf("%s   ·   %d missing   ·   %d preserved   ·   %d different", p.mode, r.gaps, r.skipped, r.different)
		if r.apply {
			summary = fmt.Sprintf("Repair   ·   %d copied   ·   %d verified   ·   %d preserved", r.copied, r.verified, r.skipped)
		}
		label(p.summary, summary, "label")
		diagnostics := fmt.Sprintf("Installer list   %d checked, %d absent, %d inaccessible", r.checked, r.manifestGaps, r.unreadable)
		if r.checked == 0 {
			diagnostics = "Installer list unavailable"
		}
		label(p.details, fmt.Sprintf("%s     •     %d component warnings     •     %d other gaps", diagnostics, r.missing, r.absent), "secondaryLabel")
		msg, c := "No missing user files. Test Options+ to confirm startup.", "label"
		switch {
		case r.report == "":
			msg, c = "Log creation failed. Launch from a writable folder.", "systemRed"
		case result.code == 1:
			msg, c = "Review the log for errors and any partial changes before continuing.", "systemRed"
		case !r.available:
			msg, c = "App or agent unavailable. Ask IT to review the log.", "systemRed"
		case r.apply:
			msg = "Choose Verify to scan again before reopening Options+."
		case r.gaps > 0 && r.busy:
			msg, c = "Quit Options+ and its agent, then scan again before repairing.", "systemOrange"
		case r.gaps > 0:
			msg = "Choose Repair to restore missing files only."
		case r.manifestGaps+r.unreadable+r.missing+r.absent > 0 || r.checked == 0:
			msg, c = "Check the log for installation warnings. Some files may be optional.", "systemOrange"
		}
		label(p.help, msg, c)
		if r.report != "" {
			label(p.logName, filepath.Base(r.report), "secondaryLabel")
		}
	default:
	}
}
func (p *panel) action(sender id) {
	if sender == p.exitButton {
		terminateApp()
		return
	}
	if p.pending != nil || p.exitRequested {
		return
	}
	for i, b := range p.buttons {
		if b != sender {
			continue
		}
		switch i {
		case 0:
			p.start("Scan")
		case 1:
			p.start("Repair")
		case 2:
			p.start("Verify")
		case 3:
			if err := exec.Command("/usr/bin/open", "-t", p.last.report).Run(); err != nil {
				label(p.help, "Could not open the log. See the launch folder.", "systemRed")
			}
		case 4:
			path, e := exportLog(p.last.report, filepath.Join(p.home, "Downloads"))
			if e != nil {
				label(p.help, "Could not export to Downloads. The original log is still available.", "systemRed")
				return
			}
			label(p.help, "Saved in Downloads as "+filepath.Base(path), "label")
		}
	}
}
func window(home, src, digest string) int {
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	pool := send(cls("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	app := send(cls("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", 0)
	p := &panel{home: home, src: src, digest: digest}
	controller, err := objc.RegisterClass("LogiRecoveryController", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("handle:"), Fn: func(_ id, _ objc.SEL, sender id) { p.action(sender) }},
		{Cmd: sel("poll:"), Fn: func(_ id, _ objc.SEL, _ id) { p.tick() }},
		{Cmd: sel("windowShouldClose:"), Fn: func(_ id, _ objc.SEL, _ id) bool { return p.requestExit() }},
		{Cmd: sel("applicationShouldTerminate:"), Fn: func(_ id, _ objc.SEL, _ id) uintptr {
			if p.requestExit() {
				return 1
			}
			return 0
		}},
		{Cmd: sel("windowWillClose:"), Fn: func(_ id, _ objc.SEL, _ id) { send(app, "terminate:", id(0)) }},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	target := send(id(controller), "new")
	send(app, "setDelegate:", target)
	p.win = send(send(cls("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", rect{0, 0, 704, 520}, 7, 2, false)
	send(p.win, "setTitle:", str("Logi Config Repair"))
	send(p.win, "setDelegate:", target)
	view := send(p.win, "contentView")
	add := func(o id, f rect) { send(o, "setFrame:", f); send(view, "addSubview:", o) }
	text := func(x, y, w, size float64, s string) id {
		o := send(cls("NSTextField"), "labelWithString:", str(s))
		font := "systemFontOfSize:"
		if size >= 16 {
			font = "boldSystemFontOfSize:"
		}
		send(o, "setFont:", send(cls("NSFont"), font, size))
		add(o, rect{x, y, w, size + 8})
		return o
	}
	p.summary = text(26, 465, 655, 21, "Configuration recovery")
	p.details = text(27, 437, 658, 13, "Scan the current Mac before repairing any files.")
	for i, title := range []string{"Scan", "Repair…", "Verify", "View Log", "Export Log"} {
		o := send(cls("NSButton"), "buttonWithTitle:target:action:", str(title), target, sel("handle:"))
		p.buttons[i] = o
		x := float64(20 + i*112)
		if i >= 3 {
			x += 81
		}
		add(o, rect{x, 380, 111, 36})
		enabled(o, i == 0)
	}
	text(28, 342, 390, 12, "USER CONFIGURATION")
	text(454, 342, 212, 12, "RESULT")
	for i, name := range []string{"settings.db", "cc_config.json", "config.json", "com.logi.optionsplus.plist", cross, flow} {
		y := float64(301 - i*36)
		line := send(cls("NSBox"), "new")
		send(line, "setBoxType:", 2)
		add(line, rect{28, y + 26, 648, 1})
		text(28, y, 420, 14, name)
		p.rows[i] = text(454, y, 220, 14, "Awaiting scan")
	}
	p.help = text(28, 67, 650, 14, "Scan and Verify leave Options+ files unchanged.")
	p.logName = text(28, 32, 525, 12, "Each scan creates a private log in the launch folder.")
	p.exitButton = send(cls("NSButton"), "buttonWithTitle:target:action:", str("Exit"), target, sel("handle:"))
	add(p.exitButton, rect{568, 22, 111, 36})
	send(cls("NSTimer"), "scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:", 0.10, target, sel("poll:"), id(0), true)
	send(p.win, "center")
	send(p.win, "makeKeyAndOrderFront:", id(0))
	send(app, "activateIgnoringOtherApps:", true)
	send(app, "run")
	return 0
}

// Only AppKit's main thread changes the panel. The worker posts its outcome
// after perform has completed file verification, cleanup and audit closure.
func (p *panel) allowExit() bool {
	if p.pending == nil {
		return true
	}
	p.exitRequested = true
	return false
}

func (p *panel) requestExit() bool {
	if p.allowExit() {
		return true
	}
	enabled(p.exitButton, false)
	label(p.help, "Exit requested. Waiting for the current operation and log to finish…", "secondaryLabel")
	return false
}

func (p *panel) finishExit(result outcome) bool {
	requested := p.exitRequested
	p.exitRequested = false
	return requested && result.code != 1 && result.r.copied == result.r.verified && result.r.report != ""
}

func terminateApp() {
	send(send(cls("NSApplication"), "sharedApplication"), "terminate:", id(0))
}

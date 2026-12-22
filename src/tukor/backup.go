// Tükör – daily backups: a dated copy of every synced app's data folder, on both machines.
//
// The main server copies its own live folders, the standby copies what it has synced. The copies
// sit in dataDir/backups/daily-<date>/<app>/ and the last 14 days are kept. A file that did not
// change since the previous backup is a hard link to that copy, so 14 days take little more room
// than one. This saves the day after a bad update or a deleted file; it is not a second disk.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

const (
	backupPrefix = "daily-"
	backupTmp    = "tmp-daily" // half-made backup; never counted as one
	backupEvery  = 10 * time.Minute
	keepFree     = 1 << 30 // bytes that must stay free on the disk
)

// backupLoop runs on every machine; only the main server makes its backup here (the standby makes
// its own right after a sync, see syncLoop).
func (n *Node) backupLoop() {
	time.Sleep(20 * time.Second) // let the apps start first
	for {
		n.mu.Lock()
		role := n.cfg.Role
		n.mu.Unlock()
		if role == "primary" {
			n.dailyBackup()
		}
		time.Sleep(backupEvery)
	}
}

// backupApps: which apps' data belongs in the backup.
func (n *Node) backupApps() []string {
	n.mu.Lock()
	role := n.cfg.Role
	n.mu.Unlock()
	if role != "primary" {
		var out []string
		for _, a := range n.syncedApps() {
			if installed(a) {
				out = append(out, a)
			}
		}
		return out
	}
	var out []string
	for id := range scanApps() {
		n.mu.Lock()
		mode := n.cfg.Apps[id]
		n.mu.Unlock()
		if mode == "" {
			mode = defaultMode(id)
		}
		if mode == "sync" {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// dailyBackup makes today's backup if there is none yet. A failed one is tried again next time.
func (n *Node) dailyBackup() {
	day := time.Now().Format("2006-01-02")
	n.mu.Lock()
	done := n.st.LastBackup == day
	n.mu.Unlock()
	if done {
		return
	}
	apps := n.backupApps()
	if len(apps) == 0 {
		return
	}
	err := makeBackup(filepath.Join(dataDir, "backups"), backupPrefix+day, apps)
	n.mu.Lock()
	prev := n.st.BackupErr
	if err != nil {
		n.st.BackupErr = err.Error()
	} else {
		n.st.BackupErr, n.st.LastBackup, n.st.BackupApps = "", day, len(apps)
	}
	n.mu.Unlock()
	switch {
	case err != nil && prev != err.Error():
		n.event("bad", "A napi mentés nem sikerült: "+err.Error())
	case err == nil && prev != "":
		n.event("ok", "A napi mentés újra működik.")
	}
	if err == nil {
		prune(backupPrefix, keepDaily)
		n.save()
	}
}

// makeBackup copies the apps' data into root/name. The folder gets its real name only when it is
// complete, so a power cut never leaves a half backup that looks finished.
func makeBackup(root, name string, apps []string) error {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	prev := latestBackup(root, name)
	tmp := filepath.Join(root, backupTmp)
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, a := range apps {
		old := ""
		if prev != "" {
			old = filepath.Join(prev, a)
		}
		if err := backupTree(dataPath(a), filepath.Join(tmp, a), old); err != nil {
			return fmt.Errorf("%s: %w", a, err)
		}
	}
	dst := filepath.Join(root, name)
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// latestBackup: the newest finished daily backup other than `not` ("" if there is none).
func latestBackup(root, not string) string {
	ents, _ := os.ReadDir(root) // sorted by name = by date
	for i := len(ents) - 1; i >= 0; i-- {
		if e := ents[i]; e.IsDir() && strings.HasPrefix(e.Name(), backupPrefix) && e.Name() != not {
			return filepath.Join(root, e.Name())
		}
	}
	return ""
}

func backupTree(src, dst, old string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) { // no data folder, or a file that is gone since we listed it
				return nil
			}
			return err
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(t, 0o700)
		}
		if !d.Type().IsRegular() || skipName(d.Name()) {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		if old != "" {
			o := filepath.Join(old, rel)
			if ofi, err := os.Lstat(o); err == nil && ofi.Mode().IsRegular() && ofi.Size() == fi.Size() && ofi.ModTime().Equal(fi.ModTime()) {
				if os.Link(o, t) == nil {
					return nil
				}
			}
		}
		if free := freeBytes(filepath.Dir(t)); free >= 0 && free-fi.Size() < keepFree {
			return fmt.Errorf("kevés a szabad hely a lemezen")
		}
		return backupFile(p, t)
	})
}

// backupFile copies one file. An app may be writing its JSON at this very moment, so a broken one
// is read again a few times (after that it is copied as it is).
func backupFile(src, dst string) error {
	for try := 0; ; try++ {
		fi, err := os.Stat(src)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if strings.HasSuffix(strings.ToLower(src), ".json") && fi.Size() < maxFileSize {
			b, err := os.ReadFile(src)
			if err != nil {
				return err
			}
			if !validContent(src, b) && try < 3 {
				time.Sleep(150 * time.Millisecond)
				continue
			}
			if err := os.WriteFile(dst, b, 0o600); err != nil {
				return err
			}
		} else if err := streamFile(src, dst); err != nil {
			return err
		}
		return os.Chtimes(dst, fi.ModTime(), fi.ModTime())
	}
}

func streamFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// freeBytes on the disk that holds dir (-1 if unknown).
func freeBytes(dir string) int64 {
	var s syscall.Statfs_t
	if syscall.Statfs(dir, &s) != nil {
		return -1
	}
	return int64(s.Bavail) * int64(s.Bsize)
}

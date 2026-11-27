package audit

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"kaboard/internal/model"
)

const (
	memory      = 5000
	maxFileSize = 32 << 20
	keepFiles   = 5
)

type Log struct {
	mu      sync.Mutex
	path    string
	limit   int64
	size    int64
	file    *os.File
	entries []model.AuditEntry
}

func Open(path string) (*Log, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	l := &Log{path: path, limit: maxFileSize}
	for _, p := range []string{rotated(path, 1), path} {
		if err := l.load(p); err != nil {
			return nil, err
		}
	}
	return l, l.open()
}

func (l *Log) load(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		var e model.AuditEntry
		if json.Unmarshal(scanner.Bytes(), &e) == nil {
			l.append(e)
		}
	}
	return scanner.Err()
}

func (l *Log) open() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	l.file, l.size = f, info.Size()
	return nil
}

func (l *Log) rotate() error {
	if err := l.file.Close(); err != nil {
		return err
	}
	for i := keepFiles - 1; i >= 1; i-- {
		if err := os.Rename(rotated(l.path, i), rotated(l.path, i+1)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.Rename(l.path, rotated(l.path, 1)); err != nil {
		return err
	}
	return l.open()
}

func rotated(path string, n int) string {
	return path + "." + strconv.Itoa(n)
}

func (l *Log) Record(e model.AuditEntry) error {
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.size+int64(len(line)) > l.limit {
		if err := l.rotate(); err != nil {
			return err
		}
	}
	l.append(e)
	n, err := l.file.Write(line)
	l.size += int64(n)
	return err
}

func (l *Log) List(limit int, query string) []model.AuditEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []model.AuditEntry{}
	for i := len(l.entries) - 1; i >= 0 && len(out) < limit; i-- {
		if e := l.entries[i]; q == "" || matches(e, q) {
			out = append(out, e)
		}
	}
	return out
}

func (l *Log) Close() error {
	return l.file.Close()
}

func (l *Log) append(e model.AuditEntry) {
	l.entries = append(l.entries, e)
	if len(l.entries) > 2*memory {
		l.entries = append([]model.AuditEntry(nil), l.entries[len(l.entries)-memory:]...)
	}
}

func matches(e model.AuditEntry, q string) bool {
	for _, f := range []string{e.User, e.IP, e.Action, e.Cluster, e.Target, e.Detail} {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

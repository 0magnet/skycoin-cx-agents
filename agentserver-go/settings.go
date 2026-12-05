package agentserver

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// settings is a text file of "key value" lines, the form of the chain spec
// and the policy, so a person can read it and no JSON is kept on disk.
type settings struct {
	keys   []string
	values map[string]string
}

func settingsMake() *settings {
	return &settings{values: map[string]string{}}
}

func (s *settings) set(key, value string) *settings {
	if strings.ContainsAny(value, "\n\r") {
		value = strings.NewReplacer("\n", " ", "\r", " ").Replace(value)
	}
	if _, found := s.values[key]; !found {
		s.keys = append(s.keys, key)
	}
	s.values[key] = value
	return s
}

func (s *settings) setInt(key string, value int64) *settings {
	return s.set(key, strconv.FormatInt(value, 10))
}

func (s *settings) setFloat(key string, value float64) *settings {
	return s.set(key, strconv.FormatFloat(value, 'f', -1, 64))
}

func (s *settings) setTime(key string, value time.Time) *settings {
	if value.IsZero() {
		return s.set(key, "")
	}
	return s.set(key, value.UTC().Format(time.RFC3339Nano))
}

func (s *settings) get(key string) string {
	return s.values[key]
}

func (s *settings) getInt(key string) int64 {
	value, _ := strconv.ParseInt(s.values[key], 10, 64)
	return value
}

func (s *settings) getFloat(key string) float64 {
	value, _ := strconv.ParseFloat(s.values[key], 64)
	return value
}

func (s *settings) getTime(key string) time.Time {
	value, _ := time.Parse(time.RFC3339Nano, s.values[key])
	return value
}

func (s *settings) bytes() []byte {
	var out bytes.Buffer
	for _, key := range s.keys {
		fmt.Fprintf(&out, "%s %s\n", key, s.values[key])
	}
	return out.Bytes()
}

// settingsWrite writes the file whole through a rename, so a reader never
// sees half of it.
func settingsWrite(path string, s *settings) error {
	return fileWriteAtomic(path, s.bytes())
}

func settingsRead(path string) (*settings, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return settingsParse(content)
}

// settingsParse reads "key value" lines.
func settingsParse(content []byte) (*settings, error) {
	s := settingsMake()
	scanner := bufio.NewScanner(bytes.NewReader(content))
	scanner.Buffer(make([]byte, 64<<10), 16<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, _ := strings.Cut(line, " ")
		s.set(key, value)
	}
	return s, scanner.Err()
}

// fileWriteAtomic writes content to path through a temporary file, readable
// only by the owner.
func fileWriteAtomic(path string, content []byte) error {
	temporary := path + ".new"
	if err := os.WriteFile(temporary, content, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func hashHex(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

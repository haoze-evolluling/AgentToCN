package asar

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	BlockSize            = 4 * 1024 * 1024
	UnpackedManifestFile = "_unpacked_manifest.json"
)

type IntegrityInfo struct {
	Algorithm string   `json:"algorithm"`
	Hash      string   `json:"hash"`
	BlockSize int      `json:"blockSize"`
	Blocks    []string `json:"blocks"`
}

type Entry struct {
	Size       int64             `json:"size,omitempty"`
	Offset     string            `json:"offset,omitempty"`
	Executable bool              `json:"executable,omitempty"`
	Unpacked   bool              `json:"unpacked,omitempty"`
	Link       string            `json:"link,omitempty"`
	Integrity  *IntegrityInfo    `json:"integrity,omitempty"`
	Files      map[string]*Entry `json:"files,omitempty"`
}

type Header struct {
	Files map[string]*Entry `json:"files"`
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func CalculateIntegrity(data []byte) *IntegrityInfo {
	hash := sha256Hex(data)
	// 空文件也有一个完整性块。单块文件直接复用整文件哈希。
	blocks := []string{hash}
	if len(data) > BlockSize {
		blocks = make([]string, 0, (len(data)-1)/BlockSize+1)
		for block := range slices.Chunk(data, BlockSize) {
			blocks = append(blocks, sha256Hex(block))
		}
	}
	return &IntegrityInfo{Algorithm: "SHA256", Hash: hash, BlockSize: BlockSize, Blocks: blocks}
}

type headerPrefix struct {
	Magic       uint32
	HeaderSize  uint32
	PayloadSize uint32
	JSONLength  uint32
}

func ReadHeader(asarPath string) (*Header, uint32, error) {
	f, err := os.Open(asarPath)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to open asar file: %w", err)
	}
	defer f.Close()
	return readHeader(f)
}

func readHeader(r io.Reader) (*Header, uint32, error) {
	var prefix headerPrefix
	if err := binary.Read(r, binary.LittleEndian, &prefix); err != nil {
		return nil, 0, fmt.Errorf("failed to read asar prefix: %w", err)
	}
	if prefix.Magic != 4 {
		return nil, 0, fmt.Errorf("invalid asar format: magic is %d (expected 4)", prefix.Magic)
	}
	if prefix.HeaderSize < prefix.JSONLength+8 || prefix.PayloadSize < prefix.JSONLength+4 {
		return nil, 0, fmt.Errorf("corrupt asar header size: headerSize=%d, jsonLength=%d", prefix.HeaderSize, prefix.JSONLength)
	}

	data := make([]byte, prefix.JSONLength)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, 0, fmt.Errorf("failed to read asar json header: %w", err)
	}
	var header Header
	if err := json.Unmarshal(data, &header); err != nil {
		return nil, 0, fmt.Errorf("failed to unmarshal asar json: %w", err)
	}
	return &header, 8 + prefix.HeaderSize, nil
}

func writeHeader(w io.Writer, root *Entry) error {
	data, err := json.Marshal(root)
	if err != nil {
		return fmt.Errorf("failed to marshal asar json header: %w", err)
	}
	length := uint32(len(data))
	aligned := (length + 3) &^ 3
	prefix := headerPrefix{Magic: 4, HeaderSize: aligned + 8, PayloadSize: aligned + 4, JSONLength: length}
	if err := binary.Write(w, binary.LittleEndian, prefix); err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	if aligned > length {
		_, err = w.Write(make([]byte, aligned-length))
	}
	return err
}

func Extract(asarPath, destDir string) error {
	archive, err := os.Open(asarPath)
	if err != nil {
		return fmt.Errorf("failed to open asar file: %w", err)
	}
	defer archive.Close()
	header, payloadOffset, err := readHeader(archive)
	if err != nil {
		return err
	}

	var unpacked []string
	var extractDir func(string, map[string]*Entry) error
	extractDir = func(dir string, files map[string]*Entry) error {
		if err := os.MkdirAll(filepath.Join(destDir, dir), 0755); err != nil {
			return err
		}
		for name, entry := range files {
			rel := filepath.Join(dir, name)
			if entry.Files != nil {
				if err := extractDir(rel, entry.Files); err != nil {
					return err
				}
				continue
			}
			dst := filepath.Join(destDir, rel)
			if filepath.Base(name) != name {
				if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
					return err
				}
			}
			var err error
			if entry.Unpacked {
				unpacked = append(unpacked, filepath.ToSlash(rel))
				err = extractUnpacked(filepath.Join(asarPath+".unpacked", rel), dst)
			} else {
				err = extractPacked(archive, payloadOffset, entry, dst)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}
	if err := extractDir("", header.Files); err != nil {
		return err
	}
	if len(unpacked) > 0 {
		data, _ := json.Marshal(unpacked)
		_ = os.WriteFile(filepath.Join(destDir, UnpackedManifestFile), data, 0644)
	}
	return nil
}

func extractUnpacked(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		// 外置文件不可读时保留空占位，重新封包时仍将其标记为外置。
		return os.WriteFile(dst, nil, 0666)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("copy unpacked file failed for %s: %w", dst, err)
	}
	return nil
}

func extractPacked(archive *os.File, payloadOffset uint32, entry *Entry, dst string) error {
	if entry.Size == 0 && entry.Offset == "" {
		return os.WriteFile(dst, nil, 0666)
	}
	offset, err := strconv.ParseInt(entry.Offset, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid file offset %q for %s: %w", entry.Offset, dst, err)
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := archive.Seek(int64(payloadOffset)+offset, io.SeekStart); err != nil {
		return fmt.Errorf("seek failed for %s: %w", dst, err)
	}
	if _, err := io.CopyN(out, archive, entry.Size); err != nil {
		return fmt.Errorf("copy failed for %s: %w", dst, err)
	}
	return nil
}

func consumeUnpackedManifest(srcDir string) map[string]bool {
	path := filepath.Join(srcDir, UnpackedManifestFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	_ = os.Remove(path)
	var paths []string
	if json.Unmarshal(data, &paths) != nil {
		return nil
	}
	unpacked := make(map[string]bool, len(paths))
	for _, name := range paths {
		unpacked[filepath.ToSlash(name)] = true
	}
	return unpacked
}

func collectFiles(srcDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel != UnpackedManifestFile {
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to walk source directory: %w", err)
	}
	slices.Sort(files)
	return files, nil
}

func (dir *Entry) addFile(rel string, file *Entry) {
	parts := strings.Split(rel, "/")
	for _, name := range parts[:len(parts)-1] {
		if dir.Files[name] == nil {
			dir.Files[name] = &Entry{Files: make(map[string]*Entry)}
		}
		dir = dir.Files[name]
	}
	dir.Files[parts[len(parts)-1]] = file
}

func Pack(srcDir, asarPath string) error {
	unpacked := consumeUnpackedManifest(srcDir)
	files, err := collectFiles(srcDir)
	if err != nil {
		return err
	}

	root := &Entry{Files: make(map[string]*Entry)}
	var payloads []string
	var offset int64
	for _, rel := range files {
		path := filepath.Join(srcDir, rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", path, err)
		}
		entry := &Entry{
			Size:      int64(len(data)),
			Integrity: CalculateIntegrity(data),
			Unpacked:  unpacked[rel] || strings.Contains(strings.ToLower(rel), "chrome-devtools-mcp"),
		}
		if !entry.Unpacked {
			entry.Offset = strconv.FormatInt(offset, 10)
			offset += entry.Size
			payloads = append(payloads, path)
		}
		root.addFile(rel, entry)
	}

	if err := os.MkdirAll(filepath.Dir(asarPath), 0755); err != nil {
		return err
	}
	out, err := os.Create(asarPath)
	if err != nil {
		return fmt.Errorf("failed to create target asar file: %w", err)
	}
	defer out.Close()
	if err := writeHeader(out, root); err != nil {
		return err
	}
	for _, path := range payloads {
		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to read payload file %s: %w", path, err)
		}
		_, err = io.Copy(out, f)
		f.Close()
		if err != nil {
			return fmt.Errorf("failed to write payload for %s: %w", path, err)
		}
	}
	return nil
}

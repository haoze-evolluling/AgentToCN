package patcher

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// 本文件移植 javaht/claude-desktop-zh-cn 的 ASAR 就地改写、Claude.exe 完整性哈希同步
// 与 cowork-svc.exe 签名校验分支修补逻辑。

type cdRawAsar struct {
	header     map[string]any
	headerJSON []byte
	dataStart  int64
	fileSize   int64
}

func cdAlign4(v int) int {
	return v + ((4 - (v % 4)) % 4)
}

func cdReadRawAsar(asarPath string) (*cdRawAsar, error) {
	data, err := os.ReadFile(asarPath)
	if err != nil {
		return nil, err
	}
	if len(data) < 16 {
		return nil, fmt.Errorf("ASAR 文件过短: %s", asarPath)
	}
	magic := binary.LittleEndian.Uint32(data[0:4])
	headerSize := binary.LittleEndian.Uint32(data[4:8])
	jsonLength := binary.LittleEndian.Uint32(data[12:16])
	if magic != 4 || int(headerSize) < int(jsonLength)+8 || 8+int(headerSize) > len(data) {
		return nil, fmt.Errorf("不支持的 ASAR 头部: %s", asarPath)
	}
	jsonBytes := data[16 : 16+int(jsonLength)]
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.UseNumber()
	var header map[string]any
	if err := dec.Decode(&header); err != nil {
		return nil, fmt.Errorf("解析 ASAR 头部失败: %w", err)
	}
	return &cdRawAsar{
		header:     header,
		headerJSON: jsonBytes,
		dataStart:  int64(8 + headerSize),
		fileSize:   int64(len(data)),
	}, nil
}

func cdFindAsarNode(header map[string]any, entryPath string) map[string]any {
	cur := header
	for _, seg := range strings.Split(entryPath, "/") {
		files, ok := cur["files"].(map[string]any)
		if !ok {
			return nil
		}
		child, ok := files[seg].(map[string]any)
		if !ok {
			return nil
		}
		cur = child
	}
	return cur
}

func cdCollectAsarEntryPaths(node map[string]any, prefix string, out *[]string) {
	files, ok := node["files"].(map[string]any)
	if !ok {
		return
	}
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, name := range keys {
		rel := name
		if prefix != "" {
			rel = prefix + "/" + name
		}
		child, ok := files[name].(map[string]any)
		if !ok {
			continue
		}
		if _, isDir := child["files"]; isDir {
			cdCollectAsarEntryPaths(child, rel, out)
		} else {
			*out = append(*out, rel)
		}
	}
}

func cdAsarEntryPaths(header map[string]any) []string {
	var paths []string
	cdCollectAsarEntryPaths(header, "", &paths)
	return paths
}

func cdAsarInt64(node map[string]any, key string) int64 {
	switch v := node[key].(type) {
	case json.Number:
		n, _ := v.Int64()
		return n
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	}
	return 0
}

func cdAsarBool(node map[string]any, key string) bool {
	v, _ := node[key].(bool)
	return v
}

func cdAsarEntryBytes(raw *cdRawAsar, fileData []byte, entryPath string) ([]byte, bool) {
	node := cdFindAsarNode(raw.header, entryPath)
	if node == nil {
		return nil, false
	}
	if _, isDir := node["files"]; isDir {
		return nil, false
	}
	offset := cdAsarInt64(node, "offset")
	size := cdAsarInt64(node, "size")
	start := raw.dataStart + offset
	end := start + size
	if offset < 0 || size < 0 || end > int64(len(fileData)) {
		return nil, false
	}
	return fileData[start:end], true
}

func cdAsarHeaderHash(asarPath string) (string, error) {
	raw, err := cdReadRawAsar(asarPath)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw.headerJSON)
	return hex.EncodeToString(sum[:]), nil
}

func cdComputeIntegrity(data []byte, blockSize int) map[string]any {
	if blockSize <= 0 {
		blockSize = 4 * 1024 * 1024
	}
	whole := sha256.Sum256(data)
	blocks := make([]any, 0, len(data)/blockSize+1)
	for i := 0; i < len(data); i += blockSize {
		end := i + blockSize
		if end > len(data) {
			end = len(data)
		}
		sum := sha256.Sum256(data[i:end])
		blocks = append(blocks, hex.EncodeToString(sum[:]))
	}
	if len(blocks) == 0 {
		blocks = append(blocks, hex.EncodeToString(whole[:]))
	}
	return map[string]any{
		"algorithm": "SHA256",
		"hash":      hex.EncodeToString(whole[:]),
		"blockSize": blockSize,
		"blocks":    blocks,
	}
}

func cdMarshalJSONNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func cdWriteAsarPrefixAndHeader(w io.Writer, headerJSON []byte) error {
	headerPayloadSize := cdAlign4(4 + len(headerJSON))
	headerSize := 4 + headerPayloadSize
	pickle := make([]byte, headerSize)
	binary.LittleEndian.PutUint32(pickle[0:4], uint32(headerPayloadSize))
	binary.LittleEndian.PutUint32(pickle[4:8], uint32(len(headerJSON)))
	copy(pickle[8:], headerJSON)
	prefix := make([]byte, 8)
	binary.LittleEndian.PutUint32(prefix[0:4], 4)
	binary.LittleEndian.PutUint32(prefix[4:8], uint32(headerSize))
	if _, err := w.Write(prefix); err != nil {
		return err
	}
	_, err := w.Write(pickle)
	return err
}

// cdUpdateAsarEntries 就地更新/新增 app.asar 条目，保留原有 payload 与 unpacked/executable 元数据。
func cdUpdateAsarEntries(asarPath, tempPath string, setEntries map[string][]byte, addEntries map[string][]byte) (int, error) {
	raw, err := cdReadRawAsar(asarPath)
	if err != nil {
		return 0, err
	}
	oldPayloadLength := raw.fileSize - raw.dataStart
	if oldPayloadLength < 0 {
		return 0, fmt.Errorf("app.asar 长度异常: %s", asarPath)
	}
	nextOffset := oldPayloadLength
	var appends [][]byte
	applied := 0

	setKeys := make([]string, 0, len(setEntries))
	for k := range setEntries {
		setKeys = append(setKeys, k)
	}
	sort.Strings(setKeys)
	for _, entryPath := range setKeys {
		content := setEntries[entryPath]
		node := cdFindAsarNode(raw.header, entryPath)
		if node == nil {
			return 0, fmt.Errorf("app.asar 缺少条目: %s", entryPath)
		}
		if _, hasLink := node["link"]; hasLink {
			return 0, fmt.Errorf("app.asar 条目是软链接，拒绝改写: %s", entryPath)
		}
		if cdAsarBool(node, "unpacked") {
			return 0, fmt.Errorf("app.asar 条目是 unpacked，拒绝改写: %s", entryPath)
		}
		node["offset"] = strconv.FormatInt(nextOffset, 10)
		node["size"] = len(content)
		if _, hasIntegrity := node["integrity"]; hasIntegrity {
			node["integrity"] = cdComputeIntegrity(content, 4*1024*1024)
		}
		appends = append(appends, content)
		nextOffset += int64(len(content))
		applied++
	}

	addKeys := make([]string, 0, len(addEntries))
	for k := range addEntries {
		addKeys = append(addKeys, k)
	}
	sort.Strings(addKeys)
	for _, entryPath := range addKeys {
		content := addEntries[entryPath]
		lastSlash := strings.LastIndex(entryPath, "/")
		if lastSlash <= 0 {
			return 0, fmt.Errorf("app.asar 条目路径无效: %s", entryPath)
		}
		parentPath := entryPath[:lastSlash]
		name := entryPath[lastSlash+1:]
		parent := cdFindAsarNode(raw.header, parentPath)
		if parent == nil {
			continue
		}
		files, ok := parent["files"].(map[string]any)
		if !ok {
			continue
		}
		if _, exists := files[name]; exists {
			continue
		}
		newNode := map[string]any{
			"size":      len(content),
			"offset":    strconv.FormatInt(nextOffset, 10),
			"integrity": cdComputeIntegrity(content, 4*1024*1024),
		}
		files[name] = newNode
		appends = append(appends, content)
		nextOffset += int64(len(content))
		applied++
	}
	if applied == 0 {
		return 0, nil
	}

	newHeaderJSON, err := cdMarshalJSONNoEscape(raw.header)
	if err != nil {
		return 0, err
	}
	src, err := os.Open(asarPath)
	if err != nil {
		return 0, err
	}
	defer src.Close()
	dst, err := os.Create(tempPath)
	if err != nil {
		return 0, err
	}
	defer dst.Close()
	if err := cdWriteAsarPrefixAndHeader(dst, newHeaderJSON); err != nil {
		return 0, err
	}
	if _, err := src.Seek(raw.dataStart, io.SeekStart); err != nil {
		return 0, err
	}
	if _, err := io.Copy(dst, src); err != nil {
		return 0, err
	}
	for _, data := range appends {
		if len(data) > 0 {
			if _, err := dst.Write(data); err != nil {
				return 0, err
			}
		}
	}
	if err := dst.Close(); err != nil {
		return 0, err
	}
	verify, err := cdReadRawAsar(tempPath)
	if err != nil {
		return 0, err
	}
	if len(cdAsarEntryPaths(verify.header)) != len(cdAsarEntryPaths(raw.header)) {
		return 0, fmt.Errorf("app.asar 头部改写后条目数不一致")
	}
	return applied, nil
}

// cdFindExeIntegrityOffsets 在 Claude.exe 中定位 app.asar / ion-dist.asar 的完整性哈希偏移。
func cdFindExeIntegrityOffsets(exeData []byte, asarNames []string) ([]int64, error) {
	const tail = `","alg":"SHA256","value":"`
	type pattern struct {
		bytes  []byte
		anchor int
	}
	patterns := make([][]pattern, len(asarNames))
	counts := make([][]int, len(asarNames))
	firstOffsets := make([][]int64, len(asarNames))
	for t, name := range asarNames {
		cands := []string{
			`{"file":"resources\\` + name + tail,
			`resources\\` + name + tail,
			`{"file":"resources/` + name + tail,
			`resources/` + name + tail,
			`resources\` + name + tail,
		}
		patterns[t] = make([]pattern, len(cands))
		counts[t] = make([]int, len(cands))
		firstOffsets[t] = make([]int64, len(cands))
		for c, cand := range cands {
			patterns[t][c] = pattern{bytes: []byte(cand), anchor: strings.Index(cand, "resources")}
		}
	}
	anchor := []byte("resources")
	for pos := 0; pos+len(anchor) <= len(exeData); {
		idx := bytes.Index(exeData[pos:], anchor)
		if idx < 0 {
			break
		}
		hit := pos + idx
		for t := range asarNames {
			for c := range patterns[t] {
				start := hit - patterns[t][c].anchor
				if start < 0 || start+len(patterns[t][c].bytes) > len(exeData) {
					continue
				}
				if bytes.Equal(exeData[start:start+len(patterns[t][c].bytes)], patterns[t][c].bytes) {
					counts[t][c]++
					if counts[t][c] == 1 {
						firstOffsets[t][c] = int64(start + len(patterns[t][c].bytes))
					}
				}
			}
		}
		pos = hit + 1
	}
	result := make([]int64, len(asarNames))
	for t, name := range asarNames {
		found := false
		for c := range patterns[t] {
			if counts[t][c] == 0 {
				continue
			}
			if counts[t][c] > 1 {
				return nil, fmt.Errorf("无法唯一定位 Claude.exe 中 %s 的完整性标记", name)
			}
			offset := firstOffsets[t][c]
			if offset+64 > int64(len(exeData)) {
				return nil, fmt.Errorf("Claude.exe 中 %s 的完整性标记越界", name)
			}
			result[t] = offset
			found = true
			break
		}
		if !found {
			return nil, fmt.Errorf("未找到 Claude.exe 中 %s 的完整性标记", name)
		}
	}
	return result, nil
}

func cdSyncClaudeExeIntegrity(resourcesDir string, backupSet *cdBackupSet, logFn func(string)) error {
	exePath := claudeDesktopExePathFromResources(resourcesDir)
	if exePath == "" {
		return nil
	}
	var targets []string
	for _, name := range []string{"app.asar", "ion-dist.asar"} {
		if fi, err := os.Stat(filepath.Join(resourcesDir, name)); err == nil && !fi.IsDir() {
			targets = append(targets, name)
		}
	}
	if len(targets) == 0 {
		return nil
	}
	exeData, err := os.ReadFile(exePath)
	if err != nil {
		return fmt.Errorf("读取 Claude.exe 失败: %w", err)
	}
	offsets, err := cdFindExeIntegrityOffsets(exeData, targets)
	if err != nil {
		return err
	}
	modified := false
	for i, name := range targets {
		hash, err := cdAsarHeaderHash(filepath.Join(resourcesDir, name))
		if err != nil {
			return err
		}
		offset := offsets[i]
		current := string(exeData[offset : offset+64])
		if current == hash {
			logFn(fmt.Sprintf("    [OK] Claude.exe 中 %s 的完整性哈希已匹配。", name))
			continue
		}
		if !cdIsHex64(current) {
			return fmt.Errorf("Claude.exe 中 %s 的完整性值不是 SHA256 十六进制字符串", name)
		}
		if !modified {
			if backupSet != nil {
				if err := backupSet.backupAppFile(exePath); err != nil {
					return fmt.Errorf("备份 Claude.exe 失败: %w", err)
				}
			}
			modified = true
		}
		copy(exeData[offset:offset+64], []byte(hash))
		logFn(fmt.Sprintf("    [+] 已更新 Claude.exe 中 %s 的完整性哈希。", name))
	}
	if modified {
		if err := os.WriteFile(exePath, exeData, 0644); err != nil {
			return fmt.Errorf("写入 Claude.exe 失败: %w", err)
		}
	}
	return nil
}

func cdIsHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// ---- cowork-svc.exe 签名校验分支修补 ----

func cdFindGoPclntabOffset(data []byte, isArm64 bool, expectedTextStart uint64) int {
	quantum := byte(1)
	if isArm64 {
		quantum = 4
	}
	magic := []byte{0xF1, 0xFF, 0xFF, 0xFF, 0x00, 0x00, quantum, 0x08}
	for searchFrom := 0; searchFrom < len(data); {
		idx := bytes.Index(data[searchFrom:], magic)
		if idx < 0 {
			return -1
		}
		i := searchFrom + idx
		if i+72 <= len(data) {
			nfunc := binary.LittleEndian.Uint64(data[i+8 : i+16])
			textStart := binary.LittleEndian.Uint64(data[i+24 : i+32])
			pclnOff := binary.LittleEndian.Uint64(data[i+64 : i+72])
			functabEnd := uint64(i) + pclnOff + nfunc*8 + 8
			if nfunc > 0 && nfunc < 500000 && textStart == expectedTextStart && pclnOff > 0 && functabEnd < uint64(len(data)) {
				return i
			}
		}
		searchFrom = i + 1
	}
	return -1
}

func cdResolveGoFuncEntry(data []byte, nameTab []byte, functabStart, functabEnd int64, funcName string, suffix bool, textVSize uint32) (uint32, int64, bool) {
	var candidates []int
	needle := append([]byte(funcName), 0)
	for from := 0; from < len(nameTab); {
		idx := bytes.Index(nameTab[from:], needle)
		if idx < 0 {
			break
		}
		i := from + idx
		if suffix {
			prev := -1
			if i > 0 {
				prev = bytes.LastIndexByte(nameTab[:i], 0)
			}
			candidates = append(candidates, prev+1)
		}
		candidates = append(candidates, i)
		from = i + 1
	}
	entries := map[uint32]int64{}
	for _, nameOff := range candidates {
		var pat [4]byte
		binary.LittleEndian.PutUint32(pat[:], uint32(int32(nameOff)))
		for searchFrom := functabStart; searchFrom < int64(len(data))-4; {
			idx := bytes.Index(data[searchFrom:], pat[:])
			if idx < 0 {
				break
			}
			x := searchFrom + int64(idx)
			if x >= functabStart+4 {
				fdStart := x - 4
				entryoff := binary.LittleEndian.Uint32(data[fdStart : fdStart+4])
				funcoff := fdStart - functabStart
				if uint64(entryoff) < uint64(textVSize) && funcoff >= 0 {
					var pair [8]byte
					binary.LittleEndian.PutUint32(pair[0:4], entryoff)
					binary.LittleEndian.PutUint32(pair[4:8], uint32(funcoff))
					pairIdx := bytes.Index(data[functabStart:], pair[:])
					if pairIdx >= 0 {
						abs := functabStart + int64(pairIdx)
						if abs >= functabStart && abs < functabEnd && (abs-functabStart)%8 == 0 {
							entries[entryoff] = (abs - functabStart) / 8
						}
					}
				}
			}
			searchFrom = x + 1
		}
	}
	if len(entries) == 0 {
		return 0, 0, false
	}
	keys := make([]uint32, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys[0], entries[keys[0]], true
}

func cdPatchCoworkService(resourcesDir string, backupSet *cdBackupSet, logFn func(string)) {
	svcPath := filepath.Join(resourcesDir, "cowork-svc.exe")
	current, err := os.ReadFile(svcPath)
	if err != nil {
		logFn("    [*] 未找到 cowork-svc.exe，跳过签名校验修补。")
		return
	}
	original := current
	if backupSet != nil {
		backupPath := filepath.Join(backupSet.root, "cowork-svc.exe")
		if data, err := os.ReadFile(backupPath); err == nil && len(data) > 0 {
			original = data
		}
	}
	if len(current) < 0x40 || current[0] != 'M' || current[1] != 'Z' {
		logFn("    [!] cowork-svc.exe 不是有效的 PE 文件，跳过。")
		return
	}
	peOff := int(binary.LittleEndian.Uint32(current[0x3C:0x40]))
	if peOff < 0 || peOff+24 > len(current) {
		logFn("    [!] cowork-svc.exe PE 头部偏移无效，跳过。")
		return
	}
	machine := binary.LittleEndian.Uint16(current[peOff+4 : peOff+6])
	isArm64 := machine == 0xAA64
	isX64 := machine == 0x8664
	if !isArm64 && !isX64 {
		logFn(fmt.Sprintf("    [!] 无法识别 cowork-svc.exe 架构 (0x%04X)，跳过。", machine))
		return
	}
	numSections := int(binary.LittleEndian.Uint16(current[peOff+6 : peOff+8]))
	optSize := int(binary.LittleEndian.Uint16(current[peOff+20 : peOff+22]))
	optOff := peOff + 24
	if optOff+32 > len(current) {
		logFn("    [!] cowork-svc.exe 可选头无效，跳过。")
		return
	}
	optMagic := binary.LittleEndian.Uint16(current[optOff : optOff+2])
	var imageBase uint64
	if optMagic == 0x20B {
		imageBase = binary.LittleEndian.Uint64(current[optOff+24 : optOff+32])
	} else {
		imageBase = uint64(binary.LittleEndian.Uint32(current[optOff+28 : optOff+32]))
	}
	var textVAddr, textRAddr, textVSize uint32
	for i := 0; i < numSections; i++ {
		s := peOff + 24 + optSize + i*40
		if s+40 > len(current) {
			break
		}
		name := strings.TrimRight(string(current[s:s+8]), "\x00")
		if name == ".text" {
			textVSize = binary.LittleEndian.Uint32(current[s+8 : s+12])
			textVAddr = binary.LittleEndian.Uint32(current[s+12 : s+16])
			textRAddr = binary.LittleEndian.Uint32(current[s+20 : s+24])
			break
		}
	}
	if textRAddr == 0 {
		logFn("    [!] cowork-svc.exe 未找到 .text 节区，跳过。")
		return
	}
	expectedTextStart := imageBase + uint64(textVAddr)
	pt := cdFindGoPclntabOffset(original, isArm64, expectedTextStart)
	if pt < 0 {
		logFn("    [!] cowork-svc.exe 未找到 Go pclntab 符号表，跳过。")
		return
	}
	nfunc := binary.LittleEndian.Uint64(original[pt+8 : pt+16])
	funcnameOff := binary.LittleEndian.Uint64(original[pt+32 : pt+40])
	pclnOff := binary.LittleEndian.Uint64(original[pt+64 : pt+72])
	nameTabStart := int64(pt) + int64(funcnameOff)
	nameTabEnd := int64(pt) + int64(pclnOff)
	if nameTabEnd > int64(len(original)) {
		nameTabEnd = int64(len(original))
	}
	if nameTabStart < 0 || nameTabStart > nameTabEnd {
		logFn("    [!] cowork-svc.exe 符号表范围无效，跳过。")
		return
	}
	nameTab := original[nameTabStart:nameTabEnd]
	functabStart := int64(pt) + int64(pclnOff)
	functabEnd := functabStart + int64(nfunc)*8
	if functabEnd > int64(len(original)) {
		logFn("    [!] cowork-svc.exe functab 越界，跳过。")
		return
	}
	runEntry, runIdx, ok1 := cdResolveGoFuncEntry(original, nameTab, functabStart, functabEnd, "main.runService", false, textVSize)
	wsEntry, _, ok2 := cdResolveGoFuncEntry(original, nameTab, functabStart, functabEnd, "main.isWindowsService", false, textVSize)
	if !ok1 || !ok2 {
		logFn("    [!] cowork-svc.exe 未能唯一定位 runService/isWindowsService，跳过。")
		return
	}
	runEnd := textVSize
	if runIdx+1 < int64(nfunc) {
		runEnd = binary.LittleEndian.Uint32(original[functabStart+(runIdx+1)*8 : functabStart+(runIdx+1)*8+4])
	}
	runStartFile := int64(runEntry) + int64(textRAddr)
	runEndFile := int64(runEnd) + int64(textRAddr)
	if runStartFile < 0 || runEndFile > int64(len(original)) || runStartFile >= runEndFile {
		logFn("    [!] cowork-svc.exe runService 范围无效，跳过。")
		return
	}
	var sites []int64
	if isArm64 {
		for f := runStartFile; f+4 <= runEndFile; f += 4 {
			w := binary.LittleEndian.Uint32(original[f : f+4])
			if (w>>26)&0x3F != 0x25 {
				continue
			}
			imm := int64(w & 0x03FFFFFF)
			if imm >= 0x02000000 {
				imm -= 0x04000000
			}
			insnEntry := f - int64(textRAddr)
			if insnEntry+imm*4 == int64(wsEntry) {
				sites = append(sites, f)
			}
		}
	} else {
		for f := runStartFile; f+5 <= runEndFile; f++ {
			if original[f] != 0xE8 {
				continue
			}
			rel := int64(int32(binary.LittleEndian.Uint32(original[f+1 : f+5])))
			insnEntry := f - int64(textRAddr)
			if insnEntry+5+rel == int64(wsEntry) {
				sites = append(sites, f)
			}
		}
	}
	if len(sites) != 1 {
		logFn(fmt.Sprintf("    [!] cowork-svc.exe 找到 %d 处 isWindowsService 调用（预期 1 处），跳过。", len(sites)))
		return
	}
	initEntry, _, okInit := cdResolveGoFuncEntry(original, nameTab, functabStart, functabEnd, "InitSignatureVerification", true, textVSize)
	if !okInit {
		logFn("    [!] cowork-svc.exe 未找到 InitSignatureVerification，跳过。")
		return
	}
	site := sites[0]
	scanEnd := site + 64
	if scanEnd > runEndFile {
		scanEnd = runEndFile
	}
	hasInitCall := false
	for f := site + 4; f < scanEnd; f++ {
		if isArm64 {
			if (f-site)%4 != 0 {
				continue
			}
			w := binary.LittleEndian.Uint32(original[f : f+4])
			if (w>>26)&0x3F != 0x25 {
				continue
			}
			imm := int64(w & 0x03FFFFFF)
			if imm >= 0x02000000 {
				imm -= 0x04000000
			}
			if uint64(f-int64(textRAddr)+imm*4) == uint64(initEntry) {
				hasInitCall = true
				break
			}
		} else {
			if original[f] != 0xE8 {
				continue
			}
			rel := int64(int32(binary.LittleEndian.Uint32(original[f+1 : f+5])))
			if uint64(f-int64(textRAddr)+5+rel) == uint64(initEntry) {
				hasInitCall = true
				break
			}
		}
	}
	if !hasInitCall {
		logFn("    [!] cowork-svc.exe 补丁点后未跟随 InitSignatureVerification 调用，跳过。")
		return
	}
	var patch []byte
	if isArm64 {
		patch = []byte{0x00, 0x00, 0x80, 0x52}
	} else {
		patch = []byte{0x31, 0xC0, 0x90, 0x90, 0x90}
	}
	if site+int64(len(patch)) > int64(len(current)) {
		logFn("    [!] cowork-svc.exe 补丁位置越界，跳过。")
		return
	}
	already := true
	for k := range patch {
		if current[site+int64(k)] != patch[k] {
			already = false
			break
		}
	}
	archLabel := "x64"
	if isArm64 {
		archLabel = "ARM64"
	}
	if already {
		logFn(fmt.Sprintf("    [OK] cowork-svc.exe (%s) 已处于补丁状态。", archLabel))
		return
	}
	if backupSet != nil {
		if err := backupSet.backupResourceFile("cowork-svc.exe"); err != nil {
			logFn(fmt.Sprintf("    [!] 备份 cowork-svc.exe 失败: %v", err))
		}
	}
	copy(current[site:site+int64(len(patch))], patch)
	if err := os.WriteFile(svcPath, current, 0644); err != nil {
		logFn(fmt.Sprintf("    [!] 写入 cowork-svc.exe 失败: %v", err))
		return
	}
	logFn(fmt.Sprintf("    [+] cowork-svc.exe (%s) 签名校验分支已修补。", archLabel))
}

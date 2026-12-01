// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/MiloCasagrande/verba/internal/cldr"
	"github.com/MiloCasagrande/verba/internal/po"
)

// flagFuzzy marks a translation that still needs review.
const flagFuzzy = "fuzzy"

// Compiler translates Gettext PO catalogs into sMO binary bundles.
type Compiler struct {
	locale string
}

// NewCompiler creates a new Compiler for the target locale.
func NewCompiler(locale string) *Compiler {
	return &Compiler{
		locale: locale,
	}
}

type segmentDesc struct {
	segType   uint8  // 0x00 literal, 0x01 var, 0x02 formatted
	strOffset uint16 // absolute file offset for literal, or var index for var
	strLen    uint16 // byte length for literal, 0 for var
	text      string // literal text
}

type variantDesc struct {
	segments []segmentDesc
	key      string
	offset   uint32
}

func makeVariantKey(segments []segmentDesc) string {
	var sb strings.Builder
	for _, s := range segments {
		sb.WriteString(fmt.Sprintf("%d:%d:%s;", s.segType, s.strOffset, s.text))
	}
	return sb.String()
}

type mf2Branch struct {
	pattern string
	body    string
}

type dynamicMessagePlan struct {
	selectorVar     string
	orderedBranches []*variantDesc
	categories      [6]*variantDesc // 0: zero, 1: one, 2: two, 3: few, 4: many, 5: other
	matrixOff       uint32
}

type messagePlan struct {
	entry       *po.Entry
	hash        uint64
	entryType   uint8 // 0x00: static, 0x01: parameterized, 0x02: dynamic
	singleVar   *variantDesc
	dynamicPlan *dynamicMessagePlan
}

// CompileFile compiles a single .po file to an output .smo file.
func (c *Compiler) CompileFile(poPath, outPath string) error {
	data, err := os.ReadFile(poPath)
	if err != nil {
		return fmt.Errorf("reading PO file %s: %w", poPath, err)
	}

	cat, err := po.Parse(string(data))
	if err != nil {
		return fmt.Errorf("parsing PO file %s: %w", poPath, err)
	}

	locale := c.locale
	if cat.Header != nil && cat.Header.Get("Language") != "" {
		locale = cat.Header.Get("Language")
	}

	entries := make([]po.Entry, 0, len(cat.Entries))
	for _, e := range cat.Entries {
		if !e.IsObsolete {
			entries = append(entries, *e)
		}
	}

	subComp := NewCompiler(locale)
	return subComp.CompileEntries(entries, outPath)
}

// CompileCatalog compiles a Catalog struct into an sMO binary file.
func (c *Compiler) CompileCatalog(cat *po.Catalog, outPath string) error {
	locale := c.locale
	if cat.Header != nil && cat.Header.Get("Language") != "" {
		locale = cat.Header.Get("Language")
	}

	entries := make([]po.Entry, 0, len(cat.Entries))
	for _, e := range cat.Entries {
		if !e.IsObsolete {
			entries = append(entries, *e)
		}
	}

	subComp := NewCompiler(locale)
	return subComp.CompileEntries(entries, outPath)
}

// CompileEntries translates PO catalog entries into an 8-byte aligned sMO binary.
func (c *Compiler) CompileEntries(entries []po.Entry, outputPath string) error {
	// Filter out obsolete entries and fuzzy (unreviewed) translations, as gettext does
	activeEntries := make([]po.Entry, 0, len(entries))
	for i := range entries {
		if entries[i].IsObsolete || entries[i].HasFlag(flagFuzzy) {
			continue
		}
		activeEntries = append(activeEntries, entries[i])
	}

	// 1. Verify 64-bit hash zero-collision invariant and step seed if necessary
	hasher, err := FindCollisionFreeSeed(activeEntries)
	if err != nil {
		return fmt.Errorf("collision-free hash initialization failed: %w", err)
	}

	// 2. Prepare message plans in catalog order
	plans := make([]messagePlan, len(activeEntries))
	for i := range activeEntries {
		e := &activeEntries[i]
		h := hasher.HashStreaming(e.MsgCtxt, e.MsgID)
		plans[i] = messagePlan{
			entry: e,
			hash:  h,
		}
		c.planMessage(&plans[i])
	}

	// 3. Compute Section Layout & Offsets
	// Pre-calculate layout offsets:
	// 0..31: Primary Header (32 bytes)
	cldrTableOffset := uint64(32)

	// CLDR Table
	cldrTable := cldr.EncodeBytecode(c.locale)
	localeDirOffset := cldrTableOffset + uint64(len(cldrTable))

	// Locale Directory: 1 entry of 24 bytes
	localeDirSize := uint64(24)
	indexTableOffset := localeDirOffset + localeDirSize

	// Index Table: len(plans) * 16 bytes
	indexTableSize := uint64(len(plans) * 16)
	jumpMatrixOffset := indexTableOffset + indexTableSize

	// Jump Matrices (for Type 0x02 entries)
	numType2 := 0
	for i := range plans {
		if plans[i].entryType == 0x02 {
			plans[i].dynamicPlan.matrixOff = uint32(jumpMatrixOffset + uint64(numType2*16))
			numType2++
		}
	}
	jumpMatrixTotalSize := uint64(numType2 * 16)
	variantPoolOffset := jumpMatrixOffset + jumpMatrixTotalSize

	// Collect unique variants and assign their offsets within the variant pool
	variantMap := make(map[string]*variantDesc)
	uniqueVariants := make([]*variantDesc, 0)
	currentVarPoolBytes := uint32(0)

	assignVariant := func(vd *variantDesc) *variantDesc {
		if existing, ok := variantMap[vd.key]; ok {
			return existing
		}
		vd.offset = uint32(variantPoolOffset) + currentVarPoolBytes
		// Size: 2 (segment_count) + 5 * num_segments
		unpaddedSize := 2 + len(vd.segments)*5
		alignedSize := (unpaddedSize + 7) &^ 7
		currentVarPoolBytes += uint32(alignedSize)
		variantMap[vd.key] = vd
		uniqueVariants = append(uniqueVariants, vd)
		return vd
	}

	// Process variants in catalog order (and branch order within dynamic message)
	for i := range plans {
		p := &plans[i]
		if p.entryType == 0x02 {
			for _, bVar := range p.dynamicPlan.orderedBranches {
				assignVariant(bVar)
			}
			for catIdx := 0; catIdx < 6; catIdx++ {
				p.dynamicPlan.categories[catIdx] = assignVariant(p.dynamicPlan.categories[catIdx])
			}
		} else {
			p.singleVar = assignVariant(p.singleVar)
		}
	}

	stringPoolOffset := variantPoolOffset + uint64(currentVarPoolBytes)

	// Collect literal strings in order and determine offsets in string pool
	stringPoolBytes := make([]byte, 0)
	stringOffsetMap := make(map[string]uint16)

	internString := func(s string) uint16 {
		if off, exists := stringOffsetMap[s]; exists {
			return off
		}
		off := uint16(stringPoolOffset + uint64(len(stringPoolBytes)))
		stringPoolBytes = append(stringPoolBytes, []byte(s)...)
		stringOffsetMap[s] = off
		return off
	}

	// Resolve literal offsets in variants
	for _, vd := range uniqueVariants {
		for sIdx := range vd.segments {
			seg := &vd.segments[sIdx]
			if seg.segType == 0x00 {
				seg.strOffset = internString(seg.text)
			}
		}
	}

	// Pad string pool to 8-byte boundary
	rem := len(stringPoolBytes) % 8
	if rem != 0 {
		stringPoolBytes = append(stringPoolBytes, make([]byte, 8-rem)...)
	}

	// 4. Construct Binary Buffer
	buf := new(bytes.Buffer)

	// Primary Header (32 bytes)
	header := make([]byte, 32)
	copy(header[0:4], "VERB")
	binary.LittleEndian.PutUint16(header[4:6], 1)    // version
	binary.LittleEndian.PutUint16(header[6:8], 0)    // flags
	binary.LittleEndian.PutUint16(header[8:10], 1)   // locale count
	binary.LittleEndian.PutUint16(header[10:12], 0)  // reserved
	binary.LittleEndian.PutUint32(header[12:16], 32) // header size
	binary.LittleEndian.PutUint64(header[16:24], cldrTableOffset)
	binary.LittleEndian.PutUint64(header[24:32], localeDirOffset)
	buf.Write(header)

	// CLDR Table
	buf.Write(cldrTable)

	// Locale Directory Entry (24 bytes)
	locDirEntry := make([]byte, 24)
	locBytes := []byte(c.locale)
	if len(locBytes) > 8 {
		locBytes = locBytes[:8]
	}
	copy(locDirEntry[0:8], locBytes)
	binary.LittleEndian.PutUint16(locDirEntry[8:10], 0xFFFF)              // fallback
	binary.LittleEndian.PutUint32(locDirEntry[10:14], uint32(len(plans))) // msg count
	binary.LittleEndian.PutUint16(locDirEntry[14:16], 0)                  // pad
	binary.LittleEndian.PutUint64(locDirEntry[16:24], indexTableOffset)   // index table offset
	buf.Write(locDirEntry)

	// Hash Index Table (sorted by 64-bit hash ascending)
	sort.Slice(plans, func(i, j int) bool {
		return plans[i].hash < plans[j].hash
	})

	for _, p := range plans {
		indexEntry := make([]byte, 16)
		binary.LittleEndian.PutUint64(indexEntry[0:8], p.hash)
		var entryOff uint32
		if p.entryType == 0x02 {
			entryOff = p.dynamicPlan.matrixOff
		} else {
			entryOff = p.singleVar.offset
		}
		binary.LittleEndian.PutUint32(indexEntry[8:12], entryOff)
		indexEntry[12] = p.entryType
		// indexEntry[13..15] are reserved (0)
		buf.Write(indexEntry)
	}

	// Jump Matrices (for Type 0x02 dynamic entries)
	// Must write in the order matrixOff was assigned!
	type2Plans := make([]*messagePlan, 0, numType2)
	for i := range plans {
		if plans[i].entryType == 0x02 {
			type2Plans = append(type2Plans, &plans[i])
		}
	}
	sort.Slice(type2Plans, func(i, j int) bool {
		return type2Plans[i].dynamicPlan.matrixOff < type2Plans[j].dynamicPlan.matrixOff
	})

	for _, p := range type2Plans {
		jumpMatrix := make([]byte, 16)
		for cIdx := 0; cIdx < 6; cIdx++ {
			binary.LittleEndian.PutUint16(jumpMatrix[cIdx*2:cIdx*2+2], uint16(p.dynamicPlan.categories[cIdx].offset))
		}
		// 4 bytes padding at end are 0
		buf.Write(jumpMatrix)
	}

	// Variant Pool
	for _, vd := range uniqueVariants {
		unpaddedSize := 2 + len(vd.segments)*5
		alignedSize := (unpaddedSize + 7) &^ 7
		vBuf := make([]byte, alignedSize)
		binary.LittleEndian.PutUint16(vBuf[0:2], uint16(len(vd.segments)))
		for sIdx, seg := range vd.segments {
			pos := 2 + sIdx*5
			vBuf[pos] = seg.segType
			binary.LittleEndian.PutUint16(vBuf[pos+1:pos+3], seg.strOffset)
			binary.LittleEndian.PutUint16(vBuf[pos+3:pos+5], seg.strLen)
		}
		buf.Write(vBuf)
	}

	// String Pool
	buf.Write(stringPoolBytes)

	// Guarantee total buffer size is divisible by 8
	finalRem := buf.Len() % 8
	if finalRem != 0 {
		buf.Write(make([]byte, 8-finalRem))
	}

	// Atomic write to disk
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil && filepath.Dir(outputPath) != "." {
		return fmt.Errorf("creating directory for output: %w", err)
	}

	tmpFile := outputPath + ".tmp"
	if err := os.WriteFile(tmpFile, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("writing temporary smo binary: %w", err)
	}

	if err := os.Rename(tmpFile, outputPath); err != nil {
		return fmt.Errorf("renaming temporary smo binary: %w", err)
	}

	return nil
}

func (c *Compiler) planMessage(plan *messagePlan) {
	e := plan.entry
	str := e.MsgStr
	if str == "" && e.MsgIDPlural == "" && len(e.MsgStrPlural) == 0 {
		str = e.MsgID
	}

	// Check if Mode B (MF2 selector with .match)
	if strings.Contains(str, ".match") {
		selVar, branches, ok := parseMF2Branches(str)
		if ok {
			plan.entryType = 0x02
			dp := &dynamicMessagePlan{
				selectorVar: selVar,
			}
			varMap := make(map[string]uint16)
			if selVar != "" {
				varMap[selVar] = 0
			}

			// Map branch bodies by pattern
			branchMap := make(map[string]string)
			for _, b := range branches {
				branchMap[b.pattern] = b.body
			}

			// Find default variant (* or other)
			defaultBody := branchMap["*"]
			if defaultBody == "" {
				defaultBody = branchMap["other"]
			}

			// Parse branches in order of appearance
			branchVarMap := make(map[string]*variantDesc)
			for _, b := range branches {
				segs := parseSegments(b.body, varMap)
				vd := &variantDesc{
					segments: segs,
					key:      makeVariantKey(segs),
				}
				branchVarMap[b.pattern] = vd
				dp.orderedBranches = append(dp.orderedBranches, vd)
			}

			var defaultVar *variantDesc
			if v, ok := branchVarMap["*"]; ok {
				defaultVar = v
			} else if v, ok := branchVarMap["other"]; ok {
				defaultVar = v
			} else {
				segs := parseSegments(defaultBody, varMap)
				defaultVar = &variantDesc{
					segments: segs,
					key:      makeVariantKey(segs),
				}
			}

			getVariant := func(catName, altName string) *variantDesc {
				if v, ok := branchVarMap[catName]; ok {
					return v
				}
				if altName != "" {
					if v, ok := branchVarMap[altName]; ok {
						return v
					}
				}
				return defaultVar
			}

			dp.categories[0] = getVariant("zero", "0")
			dp.categories[1] = getVariant("one", "1")
			dp.categories[2] = getVariant("two", "2")
			dp.categories[3] = getVariant("few", "")
			dp.categories[4] = getVariant("many", "")
			dp.categories[5] = getVariant("other", "*")

			plan.dynamicPlan = dp
			return
		}
	}

	// Check if Mode A (Gettext plurals)
	if e.MsgIDPlural != "" || len(e.MsgStrPlural) > 0 {
		plan.entryType = 0x02
		dp := &dynamicMessagePlan{
			selectorVar: "count",
		}
		varMap := make(map[string]uint16)
		varMap["count"] = 0

		strOne := e.MsgStrPlural[0]
		if strOne == "" {
			strOne = e.MsgID
		}
		strOther := e.MsgStrPlural[1]
		if strOther == "" {
			if e.MsgIDPlural != "" {
				strOther = e.MsgIDPlural
			} else {
				strOther = strOne
			}
		}

		segsOne := parseSegments(strOne, varMap)
		vdOne := &variantDesc{
			segments: segsOne,
			key:      makeVariantKey(segsOne),
		}

		segsOther := parseSegments(strOther, varMap)
		vdOther := &variantDesc{
			segments: segsOther,
			key:      makeVariantKey(segsOther),
		}

		dp.orderedBranches = []*variantDesc{vdOne, vdOther}
		dp.categories[0] = vdOther
		dp.categories[1] = vdOne
		dp.categories[2] = vdOther
		dp.categories[3] = vdOther
		dp.categories[4] = vdOther
		dp.categories[5] = vdOther

		plan.dynamicPlan = dp
		return
	}

	// Single variant (Static or Parameterized)
	varMap := make(map[string]uint16)
	segs := parseSegments(str, varMap)
	isParameterized := false
	for _, s := range segs {
		if s.segType == 0x01 || s.segType == 0x02 {
			isParameterized = true
			break
		}
	}

	if isParameterized {
		plan.entryType = 0x01
	} else {
		plan.entryType = 0x00
	}

	plan.singleVar = &variantDesc{
		segments: segs,
		key:      makeVariantKey(segs),
	}
}

func parseMF2Branches(s string) (string, []mf2Branch, bool) {
	idx := strings.Index(s, ".match")
	if idx == -1 {
		return "", nil, false
	}
	rest := s[idx+len(".match"):]
	lineEnd := strings.IndexByte(rest, '\n')
	var selLine string
	if lineEnd == -1 {
		selLine = rest
		rest = ""
	} else {
		selLine = rest[:lineEnd]
		rest = rest[lineEnd+1:]
	}
	selVar := strings.TrimSpace(selLine)
	selVar = strings.TrimPrefix(selVar, "$")

	var branches []mf2Branch
	for {
		startBrace := strings.Index(rest, "{{")
		if startBrace == -1 {
			break
		}
		pattern := strings.TrimSpace(rest[:startBrace])
		if lastNL := strings.LastIndexByte(pattern, '\n'); lastNL != -1 {
			pattern = strings.TrimSpace(pattern[lastNL+1:])
		}
		endBrace := strings.Index(rest[startBrace+2:], "}}")
		if endBrace == -1 {
			break
		}
		body := rest[startBrace+2 : startBrace+2+endBrace]
		branches = append(branches, mf2Branch{
			pattern: pattern,
			body:    body,
		})
		rest = rest[startBrace+2+endBrace+2:]
	}

	if len(branches) == 0 {
		return "", nil, false
	}
	return selVar, branches, true
}

func parseSegments(text string, varMap map[string]uint16) []segmentDesc {
	var segs []segmentDesc
	cur := 0
	for cur < len(text) {
		start := strings.IndexByte(text[cur:], '{')
		if start == -1 {
			lit := text[cur:]
			if len(lit) > 0 {
				segs = append(segs, segmentDesc{
					segType: 0x00,
					text:    lit,
					strLen:  uint16(len(lit)),
				})
			}
			break
		}

		startPos := cur + start
		if startPos > cur {
			lit := text[cur:startPos]
			segs = append(segs, segmentDesc{
				segType: 0x00,
				text:    lit,
				strLen:  uint16(len(lit)),
			})
		}

		end := strings.IndexByte(text[startPos:], '}')
		if end == -1 {
			lit := text[startPos:]
			segs = append(segs, segmentDesc{
				segType: 0x00,
				text:    lit,
				strLen:  uint16(len(lit)),
			})
			break
		}

		endPos := startPos + end
		varExpr := strings.TrimSpace(text[startPos+1 : endPos])
		varExpr = strings.TrimPrefix(varExpr, "$")
		varExpr = strings.TrimSpace(varExpr)

		var idx uint16
		if n, err := strconv.Atoi(varExpr); err == nil && n >= 0 {
			idx = uint16(n)
		} else {
			if existingIdx, ok := varMap[varExpr]; ok {
				idx = existingIdx
			} else {
				idx = uint16(len(varMap))
				varMap[varExpr] = idx
			}
		}

		segs = append(segs, segmentDesc{
			segType:   0x01,
			strOffset: idx,
			strLen:    0,
		})

		cur = endPos + 1
	}

	return segs
}

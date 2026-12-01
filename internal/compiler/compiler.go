// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/MiloCasagrande/verba/internal/cldr"
	"github.com/MiloCasagrande/verba/internal/po"
)

// sMO v2 layout constants. See docs/specs/data_model_and_format.md.
const (
	smoVersion        = 2
	headerSize        = 32
	localeEntrySize   = 40
	maxLocaleIDLen    = 16
	indexEntrySize    = 16
	variantHeaderSize = 4
	segmentSize       = 12
	matrixHeaderSize  = 40
	exactEntrySize    = 16
	noFallback        = 0xFFFF

	entryStatic        uint8 = 0x00
	entryParameterized uint8 = 0x01
	entryDynamic       uint8 = 0x02

	segLiteral  uint8 = 0x00
	segVariable uint8 = 0x01

	// flagFuzzy marks a translation that still needs review.
	flagFuzzy = "fuzzy"
	// flagMF2 marks a message written in MessageFormat 2 syntax.
	flagMF2 = "mf2-format"
	// gettextSelector is the selector variable for msgid_plural messages.
	gettextSelector = "count"
)

// Compiler translates Gettext PO catalogs into sMO binary bundles.
type Compiler struct {
	locale      string
	pluralForms string // gettext Plural-Forms header, maps msgstr[N] to categories
}

// NewCompiler creates a new Compiler for the target locale.
func NewCompiler(locale string) *Compiler {
	return &Compiler{
		locale: locale,
	}
}

type segment struct {
	kind uint8  // segLiteral or segVariable
	text string // literal text, or variable name
}

type variant struct {
	segs   []segment
	offset uint32
}

type exactMatch struct {
	value uint64
	v     *variant
}

type dynamicPlan struct {
	selector string
	slots    [6]*variant // indexed by CLDR category
	exact    []exactMatch
	offset   uint32
}

type messagePlan struct {
	hash      uint64
	entryType uint8
	variants  []*variant // in source order
	dynamic   *dynamicPlan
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
	return c.CompileCatalog(cat, outPath)
}

// CompileCatalog compiles a Catalog struct into an sMO binary file.
func (c *Compiler) CompileCatalog(cat *po.Catalog, outPath string) error {
	sub := &Compiler{locale: c.locale, pluralForms: c.pluralForms}
	if cat.Header != nil {
		if lang := cat.Header.Get("Language"); lang != "" {
			sub.locale = lang
		}
		if pf := cat.Header.Get("Plural-Forms"); pf != "" {
			sub.pluralForms = pf
		}
	}

	entries := make([]po.Entry, 0, len(cat.Entries))
	for _, e := range cat.Entries {
		entries = append(entries, *e)
	}
	return sub.CompileEntries(entries, outPath)
}

// CompileEntries translates PO catalog entries into an 8-byte aligned sMO binary.
func (c *Compiler) CompileEntries(entries []po.Entry, outputPath string) error {
	// Skip obsolete entries and fuzzy (unreviewed) translations, as gettext does
	active := make([]po.Entry, 0, len(entries))
	for i := range entries {
		if entries[i].IsObsolete || entries[i].HasFlag(flagFuzzy) {
			continue
		}
		active = append(active, entries[i])
	}

	if len(c.locale) > maxLocaleIDLen {
		return fmt.Errorf("locale %q is longer than %d bytes", c.locale, maxLocaleIDLen)
	}

	rules, err := cldr.RulesForLocale(c.locale)
	if err != nil {
		return err
	}
	formIdx, err := pluralFormIndices(rules, c.pluralForms)
	if err != nil {
		return err
	}

	plans := make([]messagePlan, len(active))
	hasher := NewHasher(0)
	seen := make(map[uint64]string, len(active))
	for i := range active {
		e := &active[i]
		key := e.Key()
		h := hasher.HashStreaming(e.MsgCtxt, e.MsgID)
		if prev, dup := seen[h]; dup {
			if prev == key {
				return fmt.Errorf("duplicate message %q (context %q)", e.MsgID, e.MsgCtxt)
			}
			return fmt.Errorf("64-bit hash collision between messages %q and %q", prev, key)
		}
		seen[h] = key

		plan, err := planMessage(e, formIdx)
		if err != nil {
			return fmt.Errorf("message %q (context %q): %w", e.MsgID, e.MsgCtxt, err)
		}
		plan.hash = h
		plans[i] = plan
	}

	data, err := c.layout(plans, cldr.Encode(rules))
	if err != nil {
		return err
	}
	return writeAtomic(outputPath, data)
}

// layout assigns offsets and serializes the catalog:
// header, locale directory, plural bytecode, hash index, jump matrices,
// variants, string pool.
func (c *Compiler) layout(plans []messagePlan, bytecode []byte) ([]byte, error) {
	dirOff := uint64(headerSize)
	pluralOff := dirOff + localeEntrySize
	indexOff := pluralOff + uint64(len(bytecode))
	cursor := indexOff + uint64(len(plans))*indexEntrySize

	for i := range plans {
		if d := plans[i].dynamic; d != nil {
			d.offset = uint32(cursor)
			cursor += matrixHeaderSize + uint64(len(d.exact))*exactEntrySize
		}
	}

	// Deduplicate identical variants and assign their offsets
	unique := make(map[string]*variant)
	var variants []*variant
	for i := range plans {
		for _, v := range plans[i].variants {
			key := variantKey(v)
			if _, ok := unique[key]; ok {
				continue
			}
			v.offset = uint32(cursor)
			cursor += uint64(align8(variantHeaderSize + len(v.segs)*segmentSize))
			unique[key] = v
			variants = append(variants, v)
		}
	}
	offsetOf := func(v *variant) uint32 { return unique[variantKey(v)].offset }

	// Strings: literals and variable names, then selector names
	stringsOff := cursor
	var pool []byte
	poolIdx := make(map[string]uint32)
	intern := func(s string) {
		if _, ok := poolIdx[s]; ok {
			return
		}
		poolIdx[s] = uint32(stringsOff + uint64(len(pool)))
		pool = append(pool, s...)
	}
	for _, v := range variants {
		for _, s := range v.segs {
			intern(s.text)
		}
	}
	for i := range plans {
		if d := plans[i].dynamic; d != nil {
			intern(d.selector)
		}
	}

	total := stringsOff + uint64(align8(len(pool)))
	if total > math.MaxUint32 {
		return nil, fmt.Errorf("catalog is %d bytes, larger than the 4 GiB sMO limit", total)
	}

	buf := bytes.NewBuffer(make([]byte, 0, total))
	le := binary.LittleEndian

	header := make([]byte, headerSize)
	copy(header[0:4], "VERB")
	le.PutUint16(header[4:6], smoVersion)
	le.PutUint16(header[8:10], 1) // locale count
	le.PutUint32(header[12:16], headerSize)
	le.PutUint64(header[16:24], pluralOff)
	le.PutUint64(header[24:32], dirOff)
	buf.Write(header)

	entry := make([]byte, localeEntrySize)
	copy(entry[0:16], c.locale)
	le.PutUint16(entry[16:18], noFallback)
	le.PutUint32(entry[20:24], uint32(len(plans)))
	le.PutUint64(entry[24:32], indexOff)
	le.PutUint32(entry[32:36], uint32(pluralOff))
	le.PutUint32(entry[36:40], uint32(len(bytecode)))
	buf.Write(entry)

	buf.Write(bytecode)

	// Hash index, sorted by hash for binary search
	sorted := make([]*messagePlan, len(plans))
	for i := range plans {
		sorted[i] = &plans[i]
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].hash < sorted[j].hash })
	for _, p := range sorted {
		idx := make([]byte, indexEntrySize)
		le.PutUint64(idx[0:8], p.hash)
		if p.dynamic != nil {
			le.PutUint32(idx[8:12], p.dynamic.offset)
		} else {
			le.PutUint32(idx[8:12], offsetOf(p.variants[0]))
		}
		idx[12] = p.entryType
		buf.Write(idx)
	}

	for i := range plans {
		d := plans[i].dynamic
		if d == nil {
			continue
		}
		m := make([]byte, matrixHeaderSize+len(d.exact)*exactEntrySize)
		le.PutUint32(m[0:4], poolIdx[d.selector])
		le.PutUint32(m[4:8], uint32(len(d.selector)))
		for cat, v := range d.slots {
			le.PutUint32(m[8+cat*4:12+cat*4], offsetOf(v))
		}
		le.PutUint32(m[32:36], uint32(len(d.exact)))
		for k, ex := range d.exact {
			pos := matrixHeaderSize + k*exactEntrySize
			le.PutUint64(m[pos:pos+8], ex.value)
			le.PutUint32(m[pos+8:pos+12], offsetOf(ex.v))
		}
		buf.Write(m)
	}

	for _, v := range variants {
		vb := make([]byte, align8(variantHeaderSize+len(v.segs)*segmentSize))
		le.PutUint16(vb[0:2], uint16(len(v.segs)))
		for k, s := range v.segs {
			pos := variantHeaderSize + k*segmentSize
			vb[pos] = s.kind
			le.PutUint32(vb[pos+4:pos+8], poolIdx[s.text])
			le.PutUint32(vb[pos+8:pos+12], uint32(len(s.text)))
		}
		buf.Write(vb)
	}

	buf.Write(pool)
	buf.Write(make([]byte, align8(len(pool))-len(pool)))
	return buf.Bytes(), nil
}

func writeAtomic(outputPath string, data []byte) error {
	if dir := filepath.Dir(outputPath); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory for output: %w", err)
		}
	}

	tmpFile := outputPath + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("writing temporary smo binary: %w", err)
	}
	if err := os.Rename(tmpFile, outputPath); err != nil {
		return fmt.Errorf("renaming temporary smo binary: %w", err)
	}
	return nil
}

func align8(n int) int {
	return (n + 7) &^ 7
}

func variantKey(v *variant) string {
	var sb strings.Builder
	for _, s := range v.segs {
		sb.WriteString(strconv.Itoa(int(s.kind)))
		sb.WriteByte(':')
		sb.WriteString(strconv.Quote(s.text))
		sb.WriteByte(';')
	}
	return sb.String()
}

func planMessage(e *po.Entry, formIdx [6]int) (messagePlan, error) {
	mf2 := e.HasFlag(flagMF2)

	if e.MsgIDPlural != "" || len(e.MsgStrPlural) > 0 {
		return planGettextPlural(e, formIdx, mf2)
	}

	str := e.MsgStr
	if str == "" {
		str = e.MsgID
	}

	if strings.Contains(str, ".match") {
		return planMatch(str)
	}

	v, err := parsePattern(str, mf2)
	if err != nil {
		return messagePlan{}, err
	}
	plan := messagePlan{entryType: entryStatic, variants: []*variant{v}}
	for _, s := range v.segs {
		if s.kind == segVariable {
			plan.entryType = entryParameterized
			break
		}
	}
	return plan, nil
}

// planGettextPlural maps msgstr[N] forms to CLDR categories.
func planGettextPlural(e *po.Entry, formIdx [6]int, mf2 bool) (messagePlan, error) {
	d := &dynamicPlan{selector: gettextSelector}
	plan := messagePlan{entryType: entryDynamic, dynamic: d}
	forms := make(map[int]*variant)

	for cat, idx := range formIdx {
		v, ok := forms[idx]
		if !ok {
			text := e.MsgStrPlural[idx]
			if text == "" {
				// Untranslated: fall back to the source singular or plural
				text = e.MsgID
				if idx > 0 && e.MsgIDPlural != "" {
					text = e.MsgIDPlural
				}
			}
			var err error
			if v, err = parsePattern(text, mf2); err != nil {
				return plan, err
			}
			forms[idx] = v
			plan.variants = append(plan.variants, v)
		}
		d.slots[cat] = v
	}
	return plan, nil
}

// planMatch compiles a single-selector MessageFormat 2 .match message.
func planMatch(s string) (messagePlan, error) {
	idx := strings.Index(s, ".match")
	selLine, rest, _ := strings.Cut(s[idx+len(".match"):], "\n")

	// The selector line may also hold the first variant: ".match $count one {{...}}"
	selFields := strings.Fields(selLine)
	var selectors []string
	for len(selFields) > 0 && (strings.HasPrefix(selFields[0], "$") || strings.HasPrefix(selFields[0], "{$")) {
		name := strings.Trim(selFields[0], "{}$")
		name, _, _ = strings.Cut(name, ":")
		selectors = append(selectors, name)
		selFields = selFields[1:]
	}
	if len(selectors) != 1 {
		return messagePlan{}, fmt.Errorf(".match needs exactly one selector variable, found %d", len(selectors))
	}
	rest = strings.Join(selFields, " ") + "\n" + rest

	d := &dynamicPlan{selector: selectors[0]}
	plan := messagePlan{entryType: entryDynamic, dynamic: d}
	var fallback *variant

	for {
		open := strings.Index(rest, "{{")
		if open == -1 {
			break
		}
		key := strings.TrimSpace(rest[:open])
		closeIdx := patternEnd(rest[open+2:])
		if closeIdx == -1 {
			return plan, fmt.Errorf("unterminated variant for key %q", key)
		}
		body := rest[open+2 : open+2+closeIdx]
		rest = rest[open+2+closeIdx+2:]

		v, err := parsePattern(body, true)
		if err != nil {
			return plan, err
		}
		plan.variants = append(plan.variants, v)

		cat, isCat := cldr.CategoryNames[key]
		switch {
		case key == "*":
			fallback = v
		case isCat:
			d.slots[cat] = v
		default:
			n, err := strconv.ParseUint(key, 10, 64)
			if err != nil {
				return plan, fmt.Errorf("unsupported .match key %q: use a plural category, a non-negative integer, or *", key)
			}
			d.exact = append(d.exact, exactMatch{value: n, v: v})
		}
	}

	if fallback == nil {
		fallback = d.slots[cldr.CategoryOther]
	}
	if fallback == nil {
		return plan, fmt.Errorf(".match is missing the * variant")
	}
	for cat := range d.slots {
		if d.slots[cat] == nil {
			d.slots[cat] = fallback
		}
	}
	return plan, nil
}

// patternEnd returns the index of the "}}" that closes a quoted pattern,
// skipping placeholders such as {$count} and backslash escapes.
func patternEnd(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			} else if i+1 < len(s) && s[i+1] == '}' {
				return i
			}
		}
	}
	return -1
}

// parsePattern splits a message into literal and variable segments.
// Placeholders are {name}, {$name}, {$name :function ...}, {0}, or the
// MF2 quoted literal {|text|}. With mf2, \{ \} \| and \\ are escapes.
// A '{' without a matching '}' is kept as literal text.
func parsePattern(text string, mf2 bool) (*variant, error) {
	v := &variant{}
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			v.segs = append(v.segs, segment{kind: segLiteral, text: lit.String()})
			lit.Reset()
		}
	}

	for i := 0; i < len(text); i++ {
		ch := text[i]
		if mf2 && ch == '\\' && i+1 < len(text) && strings.IndexByte(`{}|\`, text[i+1]) != -1 {
			lit.WriteByte(text[i+1])
			i++
			continue
		}
		if ch != '{' {
			lit.WriteByte(ch)
			continue
		}

		end := strings.IndexByte(text[i+1:], '}')
		if end == -1 {
			lit.WriteString(text[i:])
			break
		}
		expr := strings.TrimSpace(text[i+1 : i+1+end])
		i += end + 1

		if len(expr) >= 2 && strings.HasPrefix(expr, "|") && strings.HasSuffix(expr, "|") {
			lit.WriteString(expr[1 : len(expr)-1])
			continue
		}
		fields := strings.FieldsFunc(strings.TrimPrefix(expr, "$"), func(r rune) bool {
			return r == ' ' || r == ':' || r == '\t'
		})
		if len(fields) == 0 {
			return nil, fmt.Errorf("empty placeholder in %q", text)
		}
		flush()
		v.segs = append(v.segs, segment{kind: segVariable, text: fields[0]})
	}
	flush()
	return v, nil
}

// pluralFormIndices returns, for each CLDR category, the msgstr[N] index to
// use. With a Plural-Forms header, each category is mapped through the
// gettext formula applied to an integer of that category; a category with
// no integer example (such as Russian "other") uses the last form. Without
// a header, forms follow the canonical category order of the locale.
func pluralFormIndices(rules []cldr.Rule, pluralForms string) ([6]int, error) {
	var idx [6]int
	present := map[uint8]bool{cldr.CategoryOther: true}
	for _, r := range rules {
		present[r.Category] = true
	}

	if pluralForms == "" {
		order := make(map[uint8]int)
		for cat := uint8(0); cat <= cldr.CategoryOther; cat++ {
			if present[cat] {
				order[cat] = len(order)
			}
		}
		for cat := range idx {
			p, ok := order[uint8(cat)]
			if !ok {
				p = order[cldr.CategoryOther]
			}
			idx[cat] = p
		}
		return idx, nil
	}

	nplurals, formula, err := parsePluralForms(pluralForms)
	if err != nil {
		return idx, err
	}
	samples := make(map[uint8]int64)
	for _, n := range append(rangeInts(0, 1000), 1000000) {
		ops, _ := cldr.OperandsFromString(strconv.FormatInt(n, 10))
		cat := cldr.Category(rules, ops)
		if _, ok := samples[cat]; !ok {
			samples[cat] = n
		}
	}

	for cat := range idx {
		n, ok := samples[uint8(cat)]
		if !ok && !present[uint8(cat)] {
			// The locale never uses this category; reuse "other"
			n, ok = samples[cldr.CategoryOther]
		}
		form := int64(nplurals - 1)
		if ok {
			form = formula(n)
		}
		if form < 0 || form >= int64(nplurals) {
			return idx, fmt.Errorf("Plural-Forms %q gives form %d for n=%d, outside nplurals=%d", pluralForms, form, n, nplurals)
		}
		idx[cat] = int(form)
	}
	return idx, nil
}

func rangeInts(from, to int64) []int64 {
	out := make([]int64, 0, to-from+1)
	for n := from; n <= to; n++ {
		out = append(out, n)
	}
	return out
}

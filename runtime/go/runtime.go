// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package verba

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"unsafe"

	"github.com/cespare/xxhash/v2"
)

const (
	smoMagic = "VERB"

	EntryTypeStatic        uint8 = 0x00
	EntryTypeParameterized uint8 = 0x01
	EntryTypeDynamic       uint8 = 0x02

	FlagLittleEndian = 0x0001
	FlagCompressed   = 0x0002
	FlagBiDiAuto     = 0x0004
)

var (
	ErrInvalidHeader   = errors.New("invalid sMO header: magic mismatch")
	ErrUnsupportedVer  = errors.New("unsupported sMO version")
	ErrUnalignedTable  = errors.New("sub-table offset violates 8-byte alignment")
	ErrCorruptedBinary = errors.New("sMO binary data out of bounds or corrupted")
	ErrNoLocales       = errors.New("no locales present in sMO binary")
	ErrLocaleNotFound  = errors.New("target locale not found in catalog")
)

var digestPool = sync.Pool{
	New: func() any {
		return xxhash.New()
	},
}

// Args represents dynamic variables passed for interpolation.
type Args map[string]any

func (a Args) apply(o *resolveOptions) {
	o.args = a
}

// Option modifies resolution options.
type Option interface {
	apply(*resolveOptions)
}

type resolveOptions struct {
	context  string
	locale   string
	fallback string
	args     Args
}

type contextOption string

func (c contextOption) apply(o *resolveOptions) {
	o.context = string(c)
}

// Context specifies message context for disambiguation.
func Context(ctx string) Option {
	return contextOption(ctx)
}

type localeOption string

func (l localeOption) apply(o *resolveOptions) {
	o.locale = string(l)
}

// Locale specifies explicit target locale.
func Locale(loc string) Option {
	return localeOption(loc)
}

type fallbackOption string

func (f fallbackOption) apply(o *resolveOptions) {
	o.fallback = string(f)
}

// Fallback specifies custom in-code fallback string.
func Fallback(fb string) Option {
	return fallbackOption(fb)
}

// LocaleEntry represents a parsed locale directory entry.
type LocaleEntry struct {
	ID               string
	FallbackIdx      uint16
	MessageCount     uint32
	IndexTableOffset uint64
	IsRTL            bool
}

// Catalog represents a loaded, zero-copy sMO binary catalog.
type Catalog struct {
	data             []byte
	flags            uint16
	cldrTableOffset  uint64
	cldrTableSize    uint64
	locales          []LocaleEntry
	localeMap        map[string]int
	defaultLocaleIdx int
}

// LoadBytes parses and validates an sMO binary from memory.
func LoadBytes(data []byte) (*Catalog, error) {
	fileSize := uint64(len(data))
	if fileSize < 32 {
		return nil, ErrCorruptedBinary
	}

	// 1. Validate Primary Header (32 bytes)
	if string(data[0:4]) != smoMagic {
		return nil, ErrInvalidHeader
	}

	version := binary.LittleEndian.Uint16(data[4:6])
	if version != 1 {
		return nil, fmt.Errorf("%w: expected 1, got %d", ErrUnsupportedVer, version)
	}

	flags := binary.LittleEndian.Uint16(data[6:8])
	localeCount := binary.LittleEndian.Uint16(data[8:10])
	if localeCount == 0 {
		return nil, ErrNoLocales
	}

	headerSize := binary.LittleEndian.Uint32(data[12:16])
	if headerSize != 32 {
		return nil, fmt.Errorf("invalid header size: expected 32, got %d", headerSize)
	}

	cldrOffset := binary.LittleEndian.Uint64(data[16:24])
	if cldrOffset%8 != 0 || cldrOffset > fileSize {
		return nil, fmt.Errorf("%w: CLDR offset %d", ErrUnalignedTable, cldrOffset)
	}

	localeDirOffset := binary.LittleEndian.Uint64(data[24:32])
	if localeDirOffset%8 != 0 || localeDirOffset > fileSize {
		return nil, fmt.Errorf("%w: locale directory offset %d", ErrUnalignedTable, localeDirOffset)
	}

	cldrSize := uint64(0)
	if localeDirOffset >= cldrOffset {
		cldrSize = localeDirOffset - cldrOffset
	}

	// 2. Parse Locale Directory
	locEntrySize := uint64(24)
	if localeDirOffset+uint64(localeCount)*locEntrySize > fileSize {
		return nil, ErrCorruptedBinary
	}

	locales := make([]LocaleEntry, localeCount)
	localeMap := make(map[string]int, localeCount)

	for i := 0; i < int(localeCount); i++ {
		pos := localeDirOffset + uint64(i)*locEntrySize
		rawID := data[pos : pos+8]
		id := strings.TrimRight(string(rawID), "\x00")
		fallbackIdx := binary.LittleEndian.Uint16(data[pos+8 : pos+10])
		msgCount := binary.LittleEndian.Uint32(data[pos+10 : pos+14])
		indexTableOffset := binary.LittleEndian.Uint64(data[pos+16 : pos+24])

		if indexTableOffset%8 != 0 || indexTableOffset > fileSize {
			return nil, fmt.Errorf("%w: index table offset %d for locale %s", ErrUnalignedTable, indexTableOffset, id)
		}

		indexTableSize := uint64(msgCount) * 16
		if indexTableOffset+indexTableSize > fileSize {
			return nil, ErrCorruptedBinary
		}

		// Verify alignment and bounds of all entries in index table
		for m := uint32(0); m < msgCount; m++ {
			msgPos := indexTableOffset + uint64(m)*16
			entryOffset := binary.LittleEndian.Uint32(data[msgPos+8 : msgPos+12])
			if entryOffset%8 != 0 || uint64(entryOffset) > fileSize {
				return nil, fmt.Errorf("%w: entry offset %d in locale %s", ErrUnalignedTable, entryOffset, id)
			}
			entryType := data[msgPos+12]
			var minSize uint64
			switch entryType {
			case EntryTypeStatic:
				minSize = 7
			case EntryTypeParameterized:
				minSize = 2
			case EntryTypeDynamic:
				minSize = 12
			default:
				return nil, fmt.Errorf("%w: unknown entry type %d in locale %s", ErrCorruptedBinary, entryType, id)
			}
			if uint64(entryOffset)+minSize > fileSize {
				return nil, fmt.Errorf("%w: entry at %d truncated in locale %s", ErrCorruptedBinary, entryOffset, id)
			}
		}

		locales[i] = LocaleEntry{
			ID:               id,
			FallbackIdx:      fallbackIdx,
			MessageCount:     msgCount,
			IndexTableOffset: indexTableOffset,
			IsRTL:            isRTLLocale(id),
		}
		localeMap[id] = i
	}

	return &Catalog{
		data:             data,
		flags:            flags,
		cldrTableOffset:  cldrOffset,
		cldrTableSize:    cldrSize,
		locales:          locales,
		localeMap:        localeMap,
		defaultLocaleIdx: 0,
	}, nil
}

// LoadFile loads an sMO binary from disk.
func LoadFile(path string) (*Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading sMO file %s: %w", path, err)
	}
	return LoadBytes(data)
}

func (c *Catalog) readUint16(offset uint64) uint16 {
	return binary.LittleEndian.Uint16(c.data[offset : offset+2])
}

// hashKey computes xxHash64 of context + "\x00" + id without heap allocations.
func hashKey(msgctxt, msgid string) uint64 {
	totalLen := len(msgctxt) + 1 + len(msgid)
	if totalLen <= 128 {
		var stackBuf [128]byte
		copy(stackBuf[:], msgctxt)
		stackBuf[len(msgctxt)] = 0
		copy(stackBuf[len(msgctxt)+1:], msgid)
		return xxhash.Sum64(stackBuf[:totalLen])
	}

	d := digestPool.Get().(*xxhash.Digest)
	d.Reset()
	d.WriteString(msgctxt)
	d.WriteString("\x00")
	d.WriteString(msgid)
	h := d.Sum64()
	digestPool.Put(d)
	return h
}

// findEntry follows the locale fallback chain from startIdx (bounded to
// len(c.locales) hops, stopping on 0xFFFF, out-of-range, or self-referential
// parents) and returns the first matching entry for hash h.
func (c *Catalog) findEntry(startIdx int, h uint64) (*LocaleEntry, uint32, uint8, bool) {
	currentIdx := startIdx
	for hops := 0; hops < len(c.locales) && currentIdx >= 0 && currentIdx < len(c.locales); hops++ {
		loc := &c.locales[currentIdx]
		if entryOffset, entryType, ok := c.binarySearchEntry(loc, h); ok {
			return loc, entryOffset, entryType, true
		}
		if loc.FallbackIdx == 0xFFFF || int(loc.FallbackIdx) >= len(c.locales) || int(loc.FallbackIdx) == currentIdx {
			break
		}
		currentIdx = int(loc.FallbackIdx)
	}
	return nil, 0, 0, false
}

// LookupHash computes the hash and checks if it exists in the catalog.
func (c *Catalog) LookupHash(msgctxt, msgid string) (uint64, bool) {
	h := hashKey(msgctxt, msgid)
	_, _, _, ok := c.findEntry(c.defaultLocaleIdx, h)
	return h, ok
}

// Lookup resolves a static string without heap allocation.
func (c *Catalog) Lookup(msgctxt, msgid string) (string, bool) {
	h := hashKey(msgctxt, msgid)
	_, entryOffset, entryType, ok := c.findEntry(c.defaultLocaleIdx, h)
	if !ok || entryType != EntryTypeStatic {
		return "", false
	}

	if uint64(entryOffset)+7 > uint64(len(c.data)) {
		return "", false
	}
	strOffset := c.readUint16(uint64(entryOffset) + 3)
	strLen := c.readUint16(uint64(entryOffset) + 5)
	if strLen == 0 {
		return "", true
	}
	if int(strOffset)+int(strLen) > len(c.data) {
		return "", false
	}
	return unsafe.String(&c.data[strOffset], int(strLen)), true
}

func (c *Catalog) binarySearchEntry(loc *LocaleEntry, targetHash uint64) (uint32, uint8, bool) {
	low := 0
	high := int(loc.MessageCount) - 1

	for low <= high {
		mid := low + (high-low)/2
		pos := loc.IndexTableOffset + uint64(mid)*16
		entryHash := binary.LittleEndian.Uint64(c.data[pos : pos+8])

		if entryHash == targetHash {
			entryOffset := binary.LittleEndian.Uint32(c.data[pos+8 : pos+12])
			entryType := c.data[pos+12]
			return entryOffset, entryType, true
		}
		if entryHash < targetHash {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return 0, 0, false
}

// T resolves and interpolates a message string from the catalog.
func (c *Catalog) T(id string, options ...any) string {
	if len(options) == 0 {
		h := hashKey("", id)
		if loc, entryOffset, entryType, found := c.findEntry(c.defaultLocaleIdx, h); found {
			return c.resolveEntry(loc, entryOffset, entryType, nil)
		}
		return id
	}

	opts := parseOptions(options)
	if res, ok := c.resolveInCatalog(id, &opts); ok {
		return res
	}

	// In-code raw fallback
	if opts.fallback != "" {
		return interpolateFallback(opts.fallback, opts.args)
	}
	return id
}

func parseOptions(options []any) resolveOptions {
	var opts resolveOptions
	for _, opt := range options {
		switch o := opt.(type) {
		case Option:
			o.apply(&opts)
		case Args:
			opts.args = o
		case map[string]any:
			opts.args = o
		}
	}
	return opts
}

// resolveInCatalog resolves id through this catalog's locale fallback chain
// without applying the in-code (tier-3) fallback.
func (c *Catalog) resolveInCatalog(id string, opts *resolveOptions) (string, bool) {
	locIdx := c.defaultLocaleIdx
	if opts.locale != "" {
		if idx, ok := c.localeMap[opts.locale]; ok {
			locIdx = idx
		}
	}
	loc, entryOffset, entryType, found := c.findEntry(locIdx, hashKey(opts.context, id))
	if !found {
		return "", false
	}
	return c.resolveEntry(loc, entryOffset, entryType, opts.args), true
}

func interpolateFallback(fallback string, args Args) string {
	if len(args) == 0 || !strings.ContainsRune(fallback, '{') {
		return fallback
	}
	var sb strings.Builder
	sb.Grow(len(fallback))
	cur := 0
	for cur < len(fallback) {
		start := strings.IndexByte(fallback[cur:], '{')
		if start == -1 {
			sb.WriteString(fallback[cur:])
			break
		}
		sb.WriteString(fallback[cur : cur+start])
		end := strings.IndexByte(fallback[cur+start:], '}')
		if end == -1 {
			sb.WriteString(fallback[cur+start:])
			break
		}
		if inner := strings.LastIndexByte(fallback[cur+start+1:cur+start+end], '{'); inner != -1 {
			// A later '{' starts the real placeholder; emit the stray prefix literally.
			sb.WriteString(fallback[cur+start : cur+start+1+inner])
			cur += start + 1 + inner
			continue
		}
		key := strings.TrimSpace(fallback[cur+start+1 : cur+start+end])
		cleanKey := strings.TrimPrefix(key, "$")
		if val, ok := args[cleanKey]; ok {
			sb.WriteString(formatArgValue(val))
		} else if val, ok := args[key]; ok {
			sb.WriteString(formatArgValue(val))
		} else {
			sb.WriteString(fallback[cur+start : cur+start+end+1])
		}
		cur += start + end + 1
	}
	return sb.String()
}

func findSelectorValue(args Args) (any, bool) {
	if len(args) == 0 {
		return nil, false
	}
	if v, ok := args["count"]; ok {
		return v, true
	}
	if v, ok := args["n"]; ok {
		return v, true
	}
	if v, ok := args["num"]; ok {
		return v, true
	}
	if v, ok := args["0"]; ok {
		return v, true
	}
	if len(args) == 1 {
		for _, v := range args {
			return v, true
		}
	}
	for _, v := range args {
		if _, ok := ParseOperands(v); ok {
			return v, true
		}
	}
	return nil, false
}

func (c *Catalog) resolveEntry(loc *LocaleEntry, entryOffset uint32, entryType uint8, args Args) string {
	isRTL := loc.IsRTL || (c.flags&FlagBiDiAuto != 0)

	switch entryType {
	case EntryTypeStatic:
		// Static variant: segment_count is 1, literal at strOffset
		if uint64(entryOffset)+7 > uint64(len(c.data)) {
			return ""
		}
		strOffset := c.readUint16(uint64(entryOffset) + 3)
		strLen := c.readUint16(uint64(entryOffset) + 5)
		if strLen == 0 {
			return ""
		}
		if int(strOffset)+int(strLen) > len(c.data) {
			return ""
		}
		return unsafe.String(&c.data[strOffset], int(strLen))

	case EntryTypeParameterized:
		return c.interpolateVariant(entryOffset, args, isRTL)

	case EntryTypeDynamic:
		// Jump matrix lookup
		cldrBytecode := c.data[c.cldrTableOffset : c.cldrTableOffset+c.cldrTableSize]
		selVal, _ := findSelectorValue(args)
		cat := EvaluateCategory(loc.ID, cldrBytecode, selVal)
		jumpOff := uint64(entryOffset) + uint64(cat)*2
		if jumpOff+2 > uint64(len(c.data)) {
			return ""
		}
		varOffset := uint32(c.readUint16(jumpOff))
		return c.interpolateVariant(varOffset, args, isRTL)

	default:
		return ""
	}
}

// Runtime manages multiple catalogs and active locale resolution.
type Runtime struct {
	catalogs      map[string]*Catalog
	defaultLocale string
	primary       *Catalog
}

// NewRuntime creates a new Runtime instance.
func NewRuntime() *Runtime {
	return &Runtime{
		catalogs: make(map[string]*Catalog),
	}
}

// LoadCatalog registers a loaded catalog into the runtime.
func (r *Runtime) LoadCatalog(cat *Catalog) error {
	if cat == nil || len(cat.locales) == 0 {
		return ErrNoLocales
	}
	for _, loc := range cat.locales {
		r.catalogs[loc.ID] = cat
	}
	if r.primary == nil {
		r.primary = cat
		r.defaultLocale = cat.locales[0].ID
	}
	return nil
}

// LoadFile loads an sMO file and registers it.
func (r *Runtime) LoadFile(path string) (*Catalog, error) {
	cat, err := LoadFile(path)
	if err != nil {
		return nil, err
	}
	if err := r.LoadCatalog(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

// LoadBytes loads an sMO byte buffer and registers it.
func (r *Runtime) LoadBytes(data []byte) (*Catalog, error) {
	cat, err := LoadBytes(data)
	if err != nil {
		return nil, err
	}
	if err := r.LoadCatalog(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

// T resolves a message using the runtime's registered catalogs: the requested
// locale's catalog first, then the primary catalog, then the in-code fallback.
func (r *Runtime) T(id string, options ...any) string {
	opts := parseOptions(options)

	if r.primary != nil {
		targetLocale := opts.locale
		if targetLocale == "" {
			targetLocale = r.defaultLocale
		}
		targetOpts := opts
		targetOpts.locale = targetLocale
		cat, ok := r.catalogs[targetLocale]
		if !ok {
			cat = r.primary
		}
		if res, found := cat.resolveInCatalog(id, &targetOpts); found {
			return res
		}
		if cat != r.primary {
			primaryOpts := opts
			primaryOpts.locale = r.defaultLocale
			if res, found := r.primary.resolveInCatalog(id, &primaryOpts); found {
				return res
			}
		}
	}

	if opts.fallback != "" {
		return interpolateFallback(opts.fallback, opts.args)
	}
	return id
}

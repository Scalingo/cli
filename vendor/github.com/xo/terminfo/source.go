package terminfo

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

const (
	// maxSourceLength is the limit of the size of a source file. The largest
	// one known, that of NetBSD, is about 1.2 MB.
	maxSourceLength = 16 << 20
	// maxUses is the limit of the count of the entries that one entry
	// includes, as HARD_MAX_USES in ncurses.
	maxUses = 40
	// maxUseDepth is the limit of the depth of the entries that include each
	// other.
	maxUseDepth = 64
)

// The separators of the capabilities in the two forms of a source file.
const (
	terminfoSep = ','
	termcapSep  = ':'
)

// cancelledNum is the value of a cancelled num capability.
const cancelledNum = -2

// OpenSource reads the entry name from a file that holds terminal
// descriptions as text. The file can hold the source form of terminfo(5), as
// /usr/share/misc/terminfo of NetBSD does, or that of termcap(5), as
// /usr/share/misc/termcap of FreeBSD does. OpenSource converts an entry as tic
// in ncurses does. It returns ErrFileNotFound when there is no such file, or
// when the file does not hold the entry.
//
// OpenSource adds the entry to the cache of Load, so a caller must not change
// the returned value, as for Load.
func OpenSource(file, name string) (*Terminfo, error) {
	if name == "" {
		return nil, ErrEmptyTermName
	}
	buf, err := readSource(file)
	if err != nil {
		return nil, err
	}
	ti, err := decodeSource(buf, name)
	if err != nil {
		return nil, fmt.Errorf("reading %s from %s: %w", name, file, err)
	}
	ti.File = file
	addToCache(ti)
	return ti, nil
}

// readSource reads a source file, up to maxSourceLength.
func readSource(file string) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrFileNotFound
		}
		return nil, fmt.Errorf("opening source: %w", err)
	}
	defer f.Close()
	buf, err := io.ReadAll(io.LimitReader(f, maxSourceLength+1))
	if err != nil {
		return nil, fmt.Errorf("reading source: %w", err)
	}
	if len(buf) > maxSourceLength {
		return nil, ErrInvalidFileSize
	}
	return buf, nil
}

// decodeSource decodes the entry name of the source file in buf.
func decodeSource(buf []byte, name string) (*Terminfo, error) {
	s := newSource(buf)
	e, err := s.resolve(name, 0)
	if err != nil {
		return nil, err
	}
	return e.terminfo(), nil
}

// source is a source file. It decodes each entry when it is first needed.
type source struct {
	// text holds the text of each entry, by each of its names.
	text map[string][]byte
	// done holds each entry that is decoded, with the entries that it
	// includes. A nil value marks an entry that is not finished yet.
	done map[string]*sourceEntry
}

// newSource finds the entries in buf. When two entries have the same name, the
// first one wins.
func newSource(buf []byte) *source {
	s := &source{
		text: make(map[string][]byte),
		done: make(map[string]*sourceEntry),
	}
	start := -1
	add := func(end int) {
		if start == -1 {
			return
		}
		text := buf[start:end]
		names, _ := newScanner(text).names()
		for name := range strings.SplitSeq(names, "|") {
			if _, ok := s.text[name]; !ok {
				s.text[name] = text
			}
		}
	}
	for pos := 0; pos < len(buf); {
		// an entry starts at a name in the first column
		if c := buf[pos]; c != '#' && isNameStart(c) {
			add(pos)
			start = pos
		}
		i := bytes.IndexByte(buf[pos:], '\n')
		if i == -1 {
			break
		}
		pos += i + 1
	}
	add(len(buf))
	return s
}

// resolve decodes the entry name, and merges the entries that it includes.
func (s *source) resolve(name string, depth int) (*sourceEntry, error) {
	text, ok := s.text[name]
	switch {
	case !ok && depth == 0:
		return nil, ErrFileNotFound
	case !ok, depth > maxUseDepth:
		return nil, fmt.Errorf("including %s: %w", name, ErrInvalidUse)
	}
	if e, ok := s.done[name]; ok {
		if e == nil {
			// the entry includes itself
			return nil, fmt.Errorf("including %s: %w", name, ErrInvalidUse)
		}
		return e, nil
	}
	if len(text) >= maxSourceEntry {
		return nil, ErrInvalidFileSize
	}
	s.done[name] = nil
	own := parseEntry(text)
	e := own.clone()
	// the last one goes first, so that an earlier one replaces its values
	for _, use := range slices.Backward(own.uses) {
		from, err := s.resolve(use, depth+1)
		if err != nil {
			return nil, err
		}
		e.merge(from)
	}
	e.merge(own)
	s.done[name] = e
	return e, nil
}

// maxSourceEntry is the limit of the size of the text of one entry. The text
// is longer than the compiled entry, because of its comments and escapes.
const maxSourceEntry = 4 * maxFileLength

// capType is the type of a capability in a source file.
type capType int

const (
	capInvalid capType = iota
	capBool
	capNum
	capString
	// capCancel is a capability that the entry cancels, such as "am@".
	capCancel
)

// extCap is an extended capability, one that has no number of its own.
type extCap struct {
	typ       capType
	cancelled bool
	num       int
	str       []byte
}

// sourceEntry is an entry of a source file.
type sourceEntry struct {
	names string
	// sep is the separator, terminfoSep or termcapSep.
	sep byte
	// bools holds true for a present capability, and false for a cancelled
	// one.
	bools map[int]bool
	// nums holds cancelledNum for a cancelled capability.
	nums map[int]int
	// strs holds nil for a cancelled capability.
	strs map[int][]byte
	exts map[string]extCap
	// uses are the names of the entries to include.
	uses []string
}

// clone returns a copy of e.
func (e *sourceEntry) clone() *sourceEntry {
	return &sourceEntry{
		names: e.names,
		sep:   e.sep,
		bools: maps.Clone(e.bools),
		nums:  maps.Clone(e.nums),
		strs:  maps.Clone(e.strs),
		exts:  maps.Clone(e.exts),
	}
}

// merge puts the capabilities of from into e, as _nc_merge_entry in
// ncurses/tinfo/alloc_entry.c does. A capability that e cancels stays
// cancelled. One that from cancels becomes absent.
func (e *sourceEntry) merge(from *sourceEntry) {
	mergeCaps(e.bools, from.bools, func(v bool) bool { return !v })
	mergeCaps(e.nums, from.nums, func(v int) bool { return v == cancelledNum })
	mergeCaps(e.strs, from.strs, func(v []byte) bool { return v == nil })
	// a name that e cancels has no type until an included entry gives it one
	for name, v := range from.exts {
		if cur, ok := e.exts[name]; ok && cur.cancelled && !v.cancelled {
			cur.typ = v.typ
			e.exts[name] = cur
		}
	}
	mergeCaps(e.exts, from.exts, func(v extCap) bool { return v.cancelled })
}

// mergeCaps puts the values of from into to.
func mergeCaps[K comparable, V any](to, from map[K]V, cancelled func(V) bool) {
	for k, v := range from {
		if cur, ok := to[k]; ok && cancelled(cur) {
			continue
		}
		if cancelled(v) {
			delete(to, k)
		} else {
			to[k] = v
		}
	}
}

// terminfo returns e as a Terminfo, in the form that Decode gives.
func (e *sourceEntry) terminfo() *Terminfo {
	ti := &Terminfo{
		Names:          strings.Split(e.names, "|"),
		Bools:          make(map[int]bool),
		BoolsM:         make(map[int]bool),
		Nums:           e.nums,
		NumsM:          make(map[int]bool),
		Strings:        make(map[int][]byte),
		StringsM:       make(map[int]bool),
		ExtBools:       make(map[int]bool),
		ExtBoolNames:   make(map[int][]byte),
		ExtNums:        make(map[int]int),
		ExtNumNames:    make(map[int][]byte),
		ExtStrings:     make(map[int][]byte),
		ExtStringsM:    make(map[int]bool),
		ExtStringNames: make(map[int][]byte),
	}
	for i, v := range e.bools {
		if v {
			ti.Bools[i] = true
		} else {
			ti.BoolsM[i] = true
		}
	}
	for i, v := range e.nums {
		if v == cancelledNum {
			ti.NumsM[i] = true
		}
	}
	for i, v := range e.strs {
		switch {
		case v == nil:
			ti.StringsM[i] = true
		case i == AcsChars:
			ti.Strings[i] = canonicalizeAscChars(v)
		default:
			ti.Strings[i] = v
		}
	}
	for _, name := range slices.Sorted(maps.Keys(e.exts)) {
		switch v := e.exts[name]; v.typ {
		case capBool:
			i := len(ti.ExtBoolNames)
			ti.ExtBools[i], ti.ExtBoolNames[i] = !v.cancelled, []byte(name)
		case capNum:
			i := len(ti.ExtNumNames)
			ti.ExtNums[i], ti.ExtNumNames[i] = v.num, []byte(name)
		case capString:
			i := len(ti.ExtStringNames)
			ti.ExtStringNames[i] = []byte(name)
			if v.cancelled {
				ti.ExtStringsM[i] = true
			} else {
				ti.ExtStrings[i] = v.str
			}
		case capInvalid, capCancel:
			// no extended capability has one of these types
		}
	}
	return ti
}

// parseEntry parses the text of one entry, as _nc_parse_entry in
// ncurses/tinfo/parse_entry.c does. It skips a capability that is not valid.
func parseEntry(text []byte) *sourceEntry {
	sc := newScanner(text)
	names, sep := sc.names()
	e := &sourceEntry{
		names: names,
		sep:   sep,
		bools: make(map[int]bool),
		nums:  make(map[int]int),
		strs:  make(map[int][]byte),
		exts:  make(map[string]extCap),
	}
	for {
		tok, ok := sc.token()
		if !ok {
			break
		}
		if tok.name == "use" || tok.name == "tc" {
			if len(tok.str) != 0 && len(e.uses) < maxUses {
				e.uses = append(e.uses, string(tok.str))
			}
			continue
		}
		e.add(tok)
	}
	if sep == termcapSep {
		e.finishTermcap()
	} else {
		e.finishTerminfo()
	}
	return e
}

// add adds the capability tok to e.
func (e *sourceEntry) add(tok token) {
	typ, i, ok := e.lookup(tok)
	switch {
	case !ok:
		e.addExt(tok)
		return
	case typ == capInvalid:
		// a name to ignore
		return
	case tok.typ == capBool && typ == capString:
		// a string with no "=" is empty
		tok.str = []byte{}
	case tok.typ != capCancel && tok.typ != typ:
		return
	}
	switch cancel := tok.typ == capCancel; typ {
	case capBool:
		e.bools[i] = !cancel
	case capNum:
		e.nums[i] = tok.num
	case capString:
		switch {
		case cancel:
			e.strs[i] = nil
		case e.sep == termcapSep:
			e.strs[i] = convertTermcap(tok.str, stringCapKinds[i])
		default:
			e.strs[i] = tok.str
		}
	case capInvalid, capCancel:
		// lookup gives neither of these
	}
}

// addExt adds the extended capability tok to e.
func (e *sourceEntry) addExt(tok token) {
	switch tok.typ {
	case capInvalid:
		// text that is not a capability
	case capCancel:
		// the type is that of the value that it cancels, when there is one
		typ := capString
		if v, ok := e.exts[tok.name]; ok {
			typ = v.typ
		}
		e.exts[tok.name] = extCap{typ: typ, cancelled: true, num: cancelledNum}
	case capBool, capNum, capString:
		if e.sep == termcapSep && tok.typ == capString {
			tok.str = convertTermcap(tok.str, termcapPadding)
		}
		e.exts[tok.name] = extCap{typ: tok.typ, num: tok.num, str: tok.str}
	}
}

// capRef is the type and the index of a capability.
type capRef struct {
	typ capType
	i   int
}

// lookup returns the type and the index of the capability tok. The type is
// capInvalid when the name is one to ignore. It reports false when the
// capability is an extended one.
func (e *sourceEntry) lookup(tok token) (capType, int, bool) {
	index, aliases, name := terminfoIndex(), infoAliases, tok.name
	if e.sep == termcapSep {
		// ncurses compares two characters of a termcap name
		name = name[:min(len(name), 2)]
		index, aliases = termcapIndex(), capAliases
		// two names have two meanings each, and the type tells them apart
		switch {
		case tok.name == "ma" && (tok.typ == capNum || tok.typ == capCancel):
			return capNum, MaxAttributes, true
		case tok.name == "MT" && tok.typ == capString:
			return capString, SetTbMargin, true
		}
	}
	ref, ok := index[name]
	if !ok {
		alias, isAlias := aliases[tok.name]
		if isAlias && alias == "" {
			return capInvalid, 0, true
		}
		ref, ok = index[alias]
	}
	return ref.typ, ref.i, ok
}

// finishTerminfo adds what an entry in the form of terminfo leaves out, as
// postprocess_terminfo in ncurses/tinfo/parse_entry.c does. It converts the
// box characters of AIX.
func (e *sourceEntry) finishTerminfo() {
	box := e.strs[BoxChars1]
	if len(box) == 0 {
		return
	}
	acs := slices.Clone(e.strs[AcsChars])
	const codes = "lqkxjmwuvtn"
	for i := range min(len(box), len(codes)) {
		acs = append(acs, codes[i], box[i])
	}
	e.strs[AcsChars] = acs
	delete(e.strs, BoxChars1)
}

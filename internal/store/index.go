package store

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
)

// IndexFile is the derived manifest name.
const IndexFile = "index.yaml"

// Index is the derived manifest. It follows the spec shape plus additive
// fields (scope, topics, timestamp, retracted) that let recall filter without
// opening files. It is always regenerable from the object files.
type Index struct {
	Format string `yaml:"format"`
	// Segments and Retracted belong to the dkf/0.2 documents: the root lists
	// its sealed segments and carries the open months' retractions; a sealed
	// segment carries its month's retractions. A dkf/0.1 index has neither.
	Segments  []SegmentRef `yaml:"segments,omitempty"`
	Entries   []Entry      `yaml:"entries"`
	Retracted []string     `yaml:"retracted,omitempty"`
	// Unknown holds entries whose type this implementation does not
	// recognise, preserved as raw nodes: a future record type must survive a
	// rebuild unchanged, or an older tool turns a read-compatibility gap into
	// data loss in the cache. Kept apart from Entries so every consumer
	// ignores them without knowing they exist.
	Unknown []*yaml.Node `yaml:"-"`
	// kind is which document this is, deciding the keys it is written with.
	kind docKind
}

// SegmentRef is one entry of a dkf/0.2 root's segments list.
type SegmentRef struct {
	Path  string `yaml:"path" json:"path"`
	Count int    `yaml:"count" json:"count"`
}

// docKind distinguishes the flat dkf/0.1 index from the three dkf/0.2
// documents. They share one shape and differ only in which keys they carry.
type docKind int

const (
	kindFlat docKind = iota
	kindRoot
	kindSegment
	kindLegacy
)

// knownEntryType reports whether a type string is one this implementation
// maintains itself. Anything else is a newer conforming writer's row.
func knownEntryType(t string) bool {
	switch dkf.Type(t) {
	case dkf.TypeParticular, dkf.TypeClaim, dkf.TypeSynthesis, dkf.TypeMerge, dkf.TypePublish:
		return true
	}
	return false
}

// nodeField returns the scalar value for a key in a mapping node.
func nodeField(n *yaml.Node, key string) string {
	if n == nil || n.Kind != yaml.MappingNode {
		return ""
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1].Value
		}
	}
	return ""
}

// UnmarshalYAML splits entries into the typed rows this implementation
// maintains and the raw rows it merely preserves. It walks the node tree
// directly rather than decoding through a struct: yaml.v3 does not populate
// []*yaml.Node struct fields, and preservation wants the document's own
// nodes anyway, so the row survives byte-faithfully.
func (idx *Index) UnmarshalYAML(n *yaml.Node) error {
	idx.Format, idx.Entries, idx.Unknown, idx.Segments, idx.Retracted = "", nil, nil, nil, nil
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("index: expected a mapping, got kind %v", n.Kind)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		switch k.Value {
		case "format":
			idx.Format = v.Value
		case "segments":
			if err := v.Decode(&idx.Segments); err != nil {
				return err
			}
		case "retracted":
			if err := v.Decode(&idx.Retracted); err != nil {
				return err
			}
		case "entries":
			if v.Kind != yaml.SequenceNode {
				continue
			}
			for _, en := range v.Content {
				if !knownEntryType(nodeField(en, "type")) {
					idx.Unknown = append(idx.Unknown, en)
					continue
				}
				var e Entry
				if err := en.Decode(&e); err != nil {
					return err
				}
				for i := 0; i+1 < len(en.Content); i += 2 {
					if !knownEntryFields[en.Content[i].Value] {
						e.Unknown = append(e.Unknown, en.Content[i], en.Content[i+1])
					}
				}
				if e.Unknown != nil {
					e.raw = en
				}
				idx.Entries = append(idx.Entries, e)
			}
		}
	}
	return nil
}

// Entry is one index row. Field order is the on-disk order.
type Entry struct {
	ID   string   `yaml:"id" json:"id"`
	Type dkf.Type `yaml:"type" json:"type"`
	URI  string   `yaml:"uri,omitempty" json:"uri,omitempty"`
	URIs []string `yaml:"uris,omitempty" json:"uris,omitempty"`
	// Claims is the set a promotion covers. With Scope it lets a consumer
	// compute effective scope from index.yaml alone, without opening files.
	Claims  []string `yaml:"claims,omitempty" json:"claims,omitempty"`
	Subject string   `yaml:"subject,omitempty" json:"subject,omitempty"`
	// Author and DocumentAuthor mirror the object's source.author and
	// source.document.author AS WRITTEN — never resolved — so an author
	// filter can find its candidates without opening claim files.
	Author         string   `yaml:"author,omitempty" json:"author,omitempty"`
	DocumentAuthor string   `yaml:"document-author,omitempty" json:"document-author,omitempty"`
	Scope          string   `yaml:"scope,omitempty" json:"scope,omitempty"`
	Topics         []string `yaml:"topics,omitempty" json:"topics,omitempty"`
	Timestamp      string   `yaml:"timestamp,omitempty" json:"timestamp,omitempty"`
	Inputs         []string `yaml:"inputs,omitempty" json:"inputs,omitempty"`
	// Concludes mirrors a synthesis's boolean concludes, so open can be
	// computed from the index alone. Absent when the file has none, or has
	// a value that is not a boolean, exactly as a reader of the file sees it.
	Concludes *bool `yaml:"concludes,omitempty" json:"concludes,omitempty"`
	// Basis mirrors an inferred claim's basis, so staleness through it can be
	// computed from the index alone. Kept apart from Inputs: a claim entry
	// never carries inputs, and "has inputs" still means "is a synthesis".
	Basis     []string `yaml:"basis,omitempty" json:"basis,omitempty"`
	Retracted bool     `yaml:"retracted,omitempty" json:"retracted,omitempty"`
	// Unknown preserves fields a newer writer put on this entry, as
	// alternating key/value nodes — the field-level twin of Index.Unknown: a
	// rebuild is of the workspace, not of one tool's view of it, and
	// stripping a column an older tool does not know would silently degrade
	// the cache. raw is the committed entry's own mapping node, kept so the
	// unknown fields can be re-emitted in their committed positions.
	Unknown []*yaml.Node `yaml:"-" json:"-"`
	raw     *yaml.Node
}

// knownEntryFields is the on-disk field set this implementation writes.
var knownEntryFields = map[string]bool{
	"id": true, "type": true, "uri": true, "uris": true, "claims": true,
	"subject": true, "author": true, "document-author": true, "scope": true,
	"topics": true, "timestamp": true, "inputs": true, "concludes": true, "basis": true, "retracted": true,
}

// MarshalYAML emits the known fields in struct order. An entry carrying
// fields from a newer writer is re-emitted on the committed entry's own key
// skeleton — regenerated values in the committed order, unknown fields in
// their committed positions — so that preservation is byte-faithful and a
// drift check never reports a newer writer's column as a difference.
func (e Entry) MarshalYAML() (any, error) {
	type plain Entry
	var n yaml.Node
	if err := n.Encode(plain(e)); err != nil {
		return nil, err
	}
	if len(e.Unknown) == 0 {
		return &n, nil
	}
	if e.raw == nil {
		n.Content = append(n.Content, e.Unknown...)
		return &n, nil
	}
	fresh := map[string]*yaml.Node{}
	var order []string
	for i := 0; i+1 < len(n.Content); i += 2 {
		fresh[n.Content[i].Value] = n.Content[i+1]
		order = append(order, n.Content[i].Value)
	}
	key := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v} }
	merged := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	seen := map[string]bool{}
	for i := 0; i+1 < len(e.raw.Content); i += 2 {
		k, v := e.raw.Content[i], e.raw.Content[i+1]
		if !knownEntryFields[k.Value] {
			merged.Content = append(merged.Content, k, v)
			continue
		}
		if nv, ok := fresh[k.Value]; ok {
			merged.Content = append(merged.Content, key(k.Value), nv)
			seen[k.Value] = true
		}
	}
	for _, k := range order {
		if !seen[k] {
			merged.Content = append(merged.Content, key(k), fresh[k])
		}
	}
	return merged, nil
}

// EntryFor derives the index row for an object.
func EntryFor(obj dkf.Object) Entry {
	switch o := obj.(type) {
	case *dkf.Particular:
		return Entry{ID: o.ID, Type: dkf.TypeParticular, URI: o.URI}
	case *dkf.Merge:
		e := Entry{ID: o.ID, Type: dkf.TypeMerge, URIs: o.URIs, Retracted: o.Retracted != nil}
		if !o.Timestamp.IsZero() {
			e.Timestamp = dkf.FormatTime(o.Timestamp)
		}
		return e
	case *dkf.Promotion:
		e := Entry{ID: o.ID, Type: dkf.TypePublish, Claims: o.Claims, Scope: string(o.Scope), Retracted: o.Retracted != nil}
		if !o.Timestamp.IsZero() {
			e.Timestamp = dkf.FormatTime(o.Timestamp)
		}
		return e
	case dkf.Assertion:
		// An assertion entry carries its ASSERTED scope: the index is a cache
		// of the files. Effective scope is derived by combining these entries
		// with the promotion entries, which is why promotions carry claims.
		ctx := o.GetContext()
		src := o.GetSource()
		e := Entry{
			ID:             o.ObjectID(),
			Type:           o.ObjectType(),
			Subject:        o.SubjectID(),
			Author:         src.Author,
			DocumentAuthor: src.Document.Author,
			Scope:          string(ctx.Scope),
			Topics:         ctx.Topics,
			Timestamp:      dkf.FormatTime(o.GetTimestamp()),
			Inputs:         o.InputIDs(),
			Basis:          o.BasisIDs(),
			Retracted:      o.GetRetracted() != nil,
		}
		if o.GetTimestamp().IsZero() {
			e.Timestamp = ""
		}
		if s, ok := o.(*dkf.Synthesis); ok {
			e.Concludes = s.Concludes
		}
		return e
	}
	return Entry{ID: obj.ObjectID(), Type: obj.ObjectType()}
}

// BuildIndex derives a complete index from a loaded graph.
//
// It is the flat index, so its format is dkf/0.1 whatever init now writes: a
// flat document stamped dkf/0.2 would claim a layout the workspace does not
// have. BuildSharded is the dkf/0.2 counterpart.
func BuildIndex(g *Graph) *Index {
	idx := &Index{Format: dkf.Format01, Entries: []Entry{}}
	for _, obj := range g.Objects() {
		idx.Entries = append(idx.Entries, EntryFor(obj))
	}
	idx.sort()
	return idx
}

func (idx *Index) sort() {
	sort.Slice(idx.Entries, func(i, j int) bool { return idx.Entries[i].ID < idx.Entries[j].ID })
}

// Upsert inserts or replaces an entry by id, carrying across any unknown
// fields the committed entry held: an incremental update must not strip what
// a rebuild is required to preserve.
func (idx *Index) Upsert(e Entry) {
	for i := range idx.Entries {
		if idx.Entries[i].ID == e.ID {
			e.Unknown, e.raw = idx.Entries[i].Unknown, idx.Entries[i].raw
			idx.Entries[i] = e
			idx.sort()
			return
		}
	}
	idx.Entries = append(idx.Entries, e)
	idx.sort()
}

// EncodeIndex renders the index deterministically, with the keys its kind
// carries in the order the specification's examples use.
func EncodeIndex(idx *Index) ([]byte, error) {
	if idx.Entries == nil {
		idx.Entries = []Entry{}
	}
	if idx.Retracted == nil {
		idx.Retracted = []string{}
	}
	if idx.Segments == nil {
		idx.Segments = []SegmentRef{}
	}
	var doc any
	switch idx.kind {
	case kindRoot:
		doc = struct {
			Format    string       `yaml:"format"`
			Segments  []SegmentRef `yaml:"segments"`
			Entries   []Entry      `yaml:"entries"`
			Retracted []string     `yaml:"retracted"`
		}{idx.Format, idx.Segments, idx.Entries, idx.Retracted}
	case kindSegment:
		doc = struct {
			Format    string   `yaml:"format"`
			Entries   []Entry  `yaml:"entries"`
			Retracted []string `yaml:"retracted"`
		}{idx.Format, idx.Entries, idx.Retracted}
	default: // kindFlat, kindLegacy
		doc = struct {
			Format  string  `yaml:"format"`
			Entries []Entry `yaml:"entries"`
		}{idx.Format, idx.Entries}
	}
	var root yaml.Node
	if err := root.Encode(doc); err != nil {
		return nil, err
	}
	if len(idx.Unknown) > 0 {
		spliceUnknown(&root, idx.Unknown)
	}
	bareTimestamps(&root)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// spliceUnknown merges preserved rows into the encoded entries sequence in
// ascending-id order — the canonical order the file already uses.
func spliceUnknown(root *yaml.Node, unknown []*yaml.Node) {
	doc := root
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		doc = doc.Content[0]
	}
	var seq *yaml.Node
	for i := 0; i+1 < len(doc.Content); i += 2 {
		if doc.Content[i].Value == "entries" {
			seq = doc.Content[i+1]
		}
	}
	if seq == nil || seq.Kind != yaml.SequenceNode {
		return
	}
	merged := append(append([]*yaml.Node{}, seq.Content...), unknown...)
	sort.SliceStable(merged, func(i, j int) bool {
		return nodeField(merged[i], "id") < nodeField(merged[j], "id")
	})
	seq.Content = merged
}

// bareTimestamps re-tags `timestamp` values so they render unquoted, matching
// the object files (yaml.v3 would otherwise quote timestamp-looking strings).
func bareTimestamps(n *yaml.Node) {
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			if k.Value == "timestamp" && v.Kind == yaml.ScalarNode && v.Value != "" {
				v.Tag = "!!timestamp"
				v.Style = 0
			}
		}
	}
	for _, c := range n.Content {
		bareTimestamps(c)
	}
}

// IndexPath returns the absolute index file path.
func (w *Workspace) IndexPath() string { return filepath.Join(w.Root, IndexFile) }

// ReadIndex parses the committed index. Returns ErrNotFound if absent.
func (w *Workspace) ReadIndex() (*Index, []byte, error) {
	data, err := os.ReadFile(w.IndexPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("%s: %w", IndexFile, ErrNotFound)
	}
	if err != nil {
		return nil, nil, err
	}
	var idx Index
	if err := yaml.Unmarshal(data, &idx); err != nil {
		return nil, data, fmt.Errorf("%s: %w", IndexFile, err)
	}
	return &idx, data, nil
}

// WriteIndex writes the index atomically.
func (w *Workspace) WriteIndex(idx *Index) error {
	data, err := EncodeIndex(idx)
	if err != nil {
		return err
	}
	return writeAtomic(w.IndexPath(), data)
}

// RebuildIndex regenerates index.yaml from the object files, ignoring any
// existing content. Files that fail to load are skipped (they are reported by
// validate) so a rebuild always succeeds on an otherwise readable tree.
//
// In a dkf/0.2 workspace it returns the root, and a *SealedSegmentsError
// beside it when a sealed segment differs from the files (see rebuildSharded).
func (w *Workspace) RebuildIndex() (*Index, error) {
	if w.Sharded() {
		s, err := w.rebuildSharded()
		if s == nil {
			return nil, err
		}
		return s.Root, err
	}
	g, err := w.Load()
	if err != nil {
		return nil, err
	}
	idx := BuildIndex(g)
	// A rebuild regenerates every row this implementation maintains and
	// preserves the rest: a newer writer's entry types must survive an older
	// tool's rebuild. A committed index that cannot be parsed at all — git
	// conflict markers, say — is replaced wholesale, which is what a rebuild
	// over a broken file is for.
	if prev, _, rerr := w.ReadIndex(); rerr == nil {
		idx.Unknown = prev.Unknown
		byID := map[string]Entry{}
		for _, pe := range prev.Entries {
			if pe.Unknown != nil {
				byID[pe.ID] = pe
			}
		}
		for i := range idx.Entries {
			pe := byID[idx.Entries[i].ID]
			idx.Entries[i].Unknown, idx.Entries[i].raw = pe.Unknown, pe.raw
		}
	}
	if err := w.WriteIndex(idx); err != nil {
		return nil, err
	}
	return idx, nil
}

// UpsertIndex updates the entry for obj. If the index is missing or
// unparseable it falls back to a full rebuild.
func (w *Workspace) UpsertIndex(obj dkf.Object) error {
	if w.Sharded() {
		return w.upsertSharded(obj)
	}
	idx, _, err := w.ReadIndex()
	if err != nil {
		_, err = w.RebuildIndex()
		return err
	}
	idx.Format = dkf.Format01
	idx.Upsert(EntryFor(obj))
	return w.WriteIndex(idx)
}

// IndexDiff describes how the committed index differs from a rebuild.
type IndexDiff struct {
	Missing []string `json:"missing"` // in files, not in index
	Extra   []string `json:"extra"`   // in index, not in files
	Changed []string `json:"changed"` // present in both, content differs
	// BytesDiffer is true when the files differ byte-for-byte even if the
	// entry sets are equal (ordering, formatting, or format field). In a
	// dkf/0.2 workspace it concerns the root.
	BytesDiffer bool `json:"bytes_differ"`
	// The dkf/0.2 findings: ids of files in a sealed month's directories that
	// its segment lacks; segment paths absent or listed in error; and
	// retracted ids the committed documents lack or carry in excess.
	LateMerge        []string `json:"late_merge,omitempty"`
	SegmentsMissing  []string `json:"segments_missing,omitempty"`
	SegmentsExtra    []string `json:"segments_extra,omitempty"`
	RetractedMissing []string `json:"retracted_missing,omitempty"`
	RetractedExtra   []string `json:"retracted_extra,omitempty"`
}

// Clean reports whether the committed index matches a rebuild exactly.
func (d IndexDiff) Clean() bool {
	return !d.BytesDiffer && len(d.Missing)+len(d.Extra)+len(d.Changed)+len(d.LateMerge)+
		len(d.SegmentsMissing)+len(d.SegmentsExtra)+len(d.RetractedMissing)+len(d.RetractedExtra) == 0
}

// CheckIndex compares the committed index with a fresh rebuild without writing.
// A missing index is reported as every entry missing.
func (w *Workspace) CheckIndex() (IndexDiff, error) {
	if w.Sharded() {
		return w.checkSharded()
	}
	g, err := w.Load()
	if err != nil {
		return IndexDiff{}, err
	}
	want := BuildIndex(g)
	var d IndexDiff
	d.Missing, d.Extra, d.Changed = []string{}, []string{}, []string{}
	got, gotBytes, err := w.ReadIndex()
	if err != nil {
		for _, e := range want.Entries {
			d.Missing = append(d.Missing, e.ID)
		}
		d.BytesDiffer = true
		return d, nil
	}
	// The expectation is what a rebuild would actually write, which preserves
	// the committed index's unknown entry types and unknown entry fields — so
	// evidence of a newer conforming writer is never drift, and a check never
	// fails on it.
	want.Unknown = got.Unknown
	gotBy := map[string]Entry{}
	for _, e := range got.Entries {
		gotBy[e.ID] = e
	}
	// Tolerance by immutability: a MAY field mirroring an immutable property
	// of the object — scope, topics, timestamp, author, document-author —
	// that is absent from the committed entry can only mean the committed
	// index's writer predated the field, because the object cannot have
	// changed; it is masked from the rebuilt entry before comparing.
	// retracted is never masked: it mirrors the one mutable property, its
	// absence means false, and an object retracted after the index was
	// committed must fail the check.
	for i := range want.Entries {
		if ge, ok := gotBy[want.Entries[i].ID]; ok {
			want.Entries[i] = maskEntry(want.Entries[i], ge)
		}
	}
	wantBytes, err := EncodeIndex(want)
	if err != nil {
		return IndexDiff{}, err
	}
	d.BytesDiffer = !bytes.Equal(wantBytes, gotBytes)
	wantBy := map[string]Entry{}
	for _, e := range want.Entries {
		wantBy[e.ID] = e
		ge, ok := gotBy[e.ID]
		switch {
		case !ok:
			d.Missing = append(d.Missing, e.ID)
		case !entriesEqual(ge, e):
			d.Changed = append(d.Changed, e.ID)
		}
	}
	for _, e := range got.Entries {
		if _, ok := wantBy[e.ID]; !ok {
			d.Extra = append(d.Extra, e.ID)
		}
	}
	sort.Strings(d.Missing)
	sort.Strings(d.Extra)
	sort.Strings(d.Changed)
	return d, nil
}

// maskEntry returns the rebuilt entry want as the committed entry got would
// show it if nothing had changed: got's unknown fields carried across, and
// each MAY field mirroring an immutable property cleared where got lacks it.
func maskEntry(want, got Entry) Entry {
	want.Unknown, want.raw = got.Unknown, got.raw
	if got.Scope == "" {
		want.Scope = ""
	}
	if len(got.Topics) == 0 {
		want.Topics = nil
	}
	if got.Timestamp == "" {
		want.Timestamp = ""
	}
	if got.Author == "" {
		want.Author = ""
	}
	if got.DocumentAuthor == "" {
		want.DocumentAuthor = ""
	}
	return want
}

func entriesEqual(a, b Entry) bool {
	ab, _ := yaml.Marshal(a)
	bb, _ := yaml.Marshal(b)
	return bytes.Equal(ab, bb)
}

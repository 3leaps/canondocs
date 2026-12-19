// SPDX-License-Identifier: MIT OR Apache-2.0

// Package yamljcs projects YAML 1.2.2 Core Schema documents onto I-JSON
// (RFC 7493) via yamlprims' EncodeIJSONWith and canonicalizes them under
// RFC 8785 (JCS).
//
// The single-document projection follows six rules:
//
//  1. The stream holds exactly one document. A stream with no document is
//     empty_stream; more than one is multi_document_stream. An explicit empty
//     document ("---") or an explicit null is JSON null. Opt-in multi-document
//     modes process streams of one or more documents.
//  2. Integers lie in -(2^53-1) .. 2^53-1; any other is integer_outside_ijson.
//  3. Floats are finite; .nan, .inf and -.inf are non_finite_number.
//  4. Every mapping key resolves to a string; any other is non_string_key.
//     Repeated keys are duplicate_key.
//  5. Tags outside the Core Schema are unsupported_tag. Merge keys ("<<") are
//     merge_key_rejected unless merge keys are explicitly allowed.
//  6. Strings and keys contain none of the 66 Unicode noncharacters
//     (noncharacter); depth and size limits give too_deep and too_large.
//
// Ill-formed UTF-8 is invalid_utf8; any other load failure is invalid_yaml.
// The projection emits plain I-JSON text via yamlprims, which is then
// canonicalized by the canonprims canon package, so each stage has a single
// implementation.
package yamljcs

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"

	"github.com/3leaps/canonprims/canon"
	"github.com/3leaps/yamlprims/yaml"
)

// Code is a refusal code for YAML input.
type Code string

// Refusal codes.
const (
	EmptyStream         Code = "empty_stream"
	MultiDocumentStream Code = "multi_document_stream"
	IntegerOutsideIJSON Code = "integer_outside_ijson"
	NonFiniteNumber     Code = "non_finite_number"
	NonStringKey        Code = "non_string_key"
	UnsupportedTag      Code = "unsupported_tag"
	MergeKeyRejected    Code = "merge_key_rejected"
	Noncharacter        Code = "noncharacter"
	TooDeep             Code = "too_deep"
	TooLarge            Code = "too_large"
	DuplicateKey        Code = "duplicate_key"
	InvalidYAML         Code = "invalid_yaml"
	InvalidUTF8         Code = "invalid_utf8"
)

// Refusal reports YAML input outside the projection's domain.
type Refusal struct {
	// Code is the normative refusal code.
	Code Code
	// Offset is an informative byte offset into the YAML input, or -1 when
	// the refusal has no source position.
	Offset int
	// Message is a short human-readable description.
	Message string
}

// Error implements error.
func (r *Refusal) Error() string {
	if r.Offset >= 0 {
		return fmt.Sprintf("%s: %s at byte %d", r.Code, r.Message, r.Offset)
	}
	return fmt.Sprintf("%s: %s", r.Code, r.Message)
}

// Options controls loading and canonicalization.
type Options struct {
	// Limits bounds the YAML input. MaxBytes applies to the input only;
	// depth, members and string bytes also apply to the projected JSON,
	// whose size is bounded by the YAML loader's node, alias and output budgets.
	Limits canon.Limits
	// AllowMergeKeys applies "<<" merge keys instead of refusing them.
	AllowMergeKeys bool
}

// DefaultLimits returns the canondocs default limits: 16 MiB input, depth 64,
// 65536 members per object, 4 MiB per string.
func DefaultLimits() canon.Limits {
	return canon.Limits{
		MaxBytes:         16 << 20,
		MaxDepth:         64,
		MaxObjectMembers: 65536,
		MaxStringBytes:   4 << 20,
	}
}

// maxYAMLDepth is the largest depth the YAML loader accepts.
const maxYAMLDepth = 255

// LoadOptions returns the yamlprims options used for o: unknown tags
// rejected, merge keys rejected unless allowed, and loader/projection budgets
// derived from the limits. Budgets the loader requires to be at least 1 are
// raised to 1; pre-checks enforce exact zero limits.
func LoadOptions(o Options) yaml.Options {
	y := yaml.DefaultIJSONOptions()
	y.UnknownTags = yaml.UnknownTagsReject
	if o.AllowMergeKeys {
		y.MergeKeys = yaml.MergeKeysApply
	} else {
		y.MergeKeys = yaml.MergeKeysReject
	}
	l := o.Limits
	y.Limits.MaxInputBytes = atLeast1(l.MaxBytes)
	y.Limits.MaxDepth = min(atLeast1(l.MaxDepth), maxYAMLDepth)
	y.Limits.MaxScalarBytes = atLeast1(l.MaxStringBytes)
	// A key's weight is its string bytes plus a fixed per-node charge.
	y.Limits.MaxKeyBytes = satAdd(atLeast1(l.MaxStringBytes), int(yaml.NodeOverhead))
	y.Limits.MaxMappingEntries = atLeast1(l.MaxObjectMembers)
	// Two documents are enough to tell a single-document stream from a
	// multi-document one.
	y.Limits.MaxDocuments = 2
	y.Limits.MaxOwnedBytes = max(y.Limits.MaxOwnedBytes, y.Limits.MaxScalarBytes, y.Limits.MaxKeyBytes)
	y.Limits.MaxOutputBytes = max(y.Limits.MaxOutputBytes, atLeast1(l.MaxBytes))
	return y
}

// checkZeroLimits enforces exact zero limits on a loaded YAML node tree where
// yaml.Options.Validate() requires positive (>= 1) budgets.
func checkZeroLimits(root yaml.Node, l canon.Limits) error {
	if l.MaxDepth > 0 && l.MaxStringBytes > 0 && l.MaxObjectMembers > 0 {
		return nil
	}
	stack := []yaml.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		v := n.Value()
		switch v.Kind() {
		case yaml.ValueKindString:
			if l.MaxStringBytes <= 0 {
				if s, ok := v.AsStr(); ok && len(s) > 0 {
					return &Refusal{Code: TooLarge, Offset: nodeOffset(n), Message: "string exceeds max string bytes"}
				}
			}
		case yaml.ValueKindSequence:
			if l.MaxDepth <= 0 {
				return &Refusal{Code: TooDeep, Offset: nodeOffset(n), Message: "nesting exceeds max depth"}
			}
			items, _ := v.AsSequence()
			for i := len(items) - 1; i >= 0; i-- {
				stack = append(stack, items[i])
			}
		case yaml.ValueKindMapping:
			if l.MaxDepth <= 0 {
				return &Refusal{Code: TooDeep, Offset: nodeOffset(n), Message: "nesting exceeds max depth"}
			}
			m, _ := v.AsMapping()
			if l.MaxObjectMembers <= 0 && m.Len() > 0 {
				return &Refusal{Code: TooLarge, Offset: nodeOffset(n), Message: "mapping exceeds max object members"}
			}
			for i := m.Len() - 1; i >= 0; i-- {
				k, val := m.At(i)
				stack = append(stack, val, k)
			}
		}
	}
	return nil
}

// encodeNode projects one loaded YAML node to I-JSON bytes via yamlprims'
// EncodeIJSONWith, enforcing exact zero-limit pre-checks where yaml.Options
// requires positive budgets.
func encodeNode(n yaml.Node, o Options, yopts yaml.Options, multiDoc bool) ([]byte, error) {
	if err := checkZeroLimits(n, o.Limits); err != nil {
		return nil, err
	}
	s, yerr := yaml.EncodeIJSONWith(n, yopts)
	if yerr != nil {
		return nil, fromYAMLError(yerr, multiDoc)
	}
	return []byte(s), nil
}

// ToJSON loads input as a single YAML document and returns it as I-JSON text
// (not canonical). Failures are *Refusal.
func ToJSON(input []byte, o Options) ([]byte, error) {
	if len(input) > max(o.Limits.MaxBytes, 0) {
		return nil, &Refusal{Code: TooLarge, Offset: max(o.Limits.MaxBytes, 0), Message: "input exceeds max bytes"}
	}
	yopts := LoadOptions(o)
	docs, yerr := yaml.LoadAllBytes(input, yopts)
	if yerr != nil {
		return nil, fromYAMLError(yerr, false)
	}
	switch len(docs) {
	case 0:
		return nil, &Refusal{Code: EmptyStream, Offset: 0, Message: "stream holds no document"}
	case 1:
	default:
		return nil, &Refusal{Code: MultiDocumentStream, Offset: docOffset(docs[1]), Message: "stream holds more than one document"}
	}
	return encodeNode(docs[0].IntoRoot(), o, yopts, false)
}

// Canonicalize returns the RFC 8785 canonical bytes of the single YAML
// document in input.
func Canonicalize(input []byte, o Options) ([]byte, error) {
	j, err := ToJSON(input, o)
	if err != nil {
		return nil, err
	}
	out, err := canon.Canonicalize(canon.JCS, j, projectionLimits(o.Limits))
	return out, fromCanon(err)
}

// SortCanonicalSet returns the canonical set form of the YAML document in
// input, which must be a sequence: elements sorted by their canonical bytes,
// with no two identical.
func SortCanonicalSet(input []byte, o Options) ([]byte, error) {
	j, err := ToJSON(input, o)
	if err != nil {
		return nil, err
	}
	out, err := canon.SortCanonicalSet(j, projectionLimits(o.Limits))
	return out, fromCanon(err)
}

// CanonicalizeStream loads a YAML stream of one or more documents and returns
// the RFC 8785 canonical bytes of each document in order. Aggregate canonical
// output across all documents is bounded by LoadOptions(o).Limits.MaxOutputBytes.
func CanonicalizeStream(input []byte, o Options) ([][]byte, error) {
	return canonicalizeStreamWithBudget(input, o, 0, 0)
}

// canonicalizeStreamWithBudget loads and canonicalizes every document in input
// while enforcing a shared output ceiling across all documents plus framing
// overhead (frameBase bytes for the envelope plus framePerDoc bytes per
// document).
func canonicalizeStreamWithBudget(input []byte, o Options, frameBase, framePerDoc int) ([][]byte, error) {
	if len(input) > max(o.Limits.MaxBytes, 0) {
		return nil, &Refusal{Code: TooLarge, Offset: max(o.Limits.MaxBytes, 0), Message: "input exceeds max bytes"}
	}
	yopts := LoadOptions(o)
	yopts.Limits.MaxDocuments = yaml.DefaultIJSONOptions().Limits.MaxDocuments
	maxOut := yopts.Limits.MaxOutputBytes
	docs, yerr := yaml.LoadAllBytes(input, yopts)
	if yerr != nil {
		return nil, fromYAMLError(yerr, true)
	}
	if len(docs) == 0 {
		return nil, &Refusal{Code: EmptyStream, Offset: 0, Message: "stream holds no document"}
	}
	pl := projectionLimits(o.Limits)
	out := make([][]byte, 0, len(docs))
	used := frameBase
	if used > maxOut {
		return nil, &Refusal{Code: TooLarge, Offset: -1, Message: "multi-document output exceeds max output bytes"}
	}
	for i, doc := range docs {
		docOpts := yopts
		rem := maxOut - used
		if rem < 1 {
			return nil, &Refusal{Code: TooLarge, Offset: docOffset(doc), Message: "multi-document output exceeds max output bytes"}
		}
		docOpts.Limits.MaxOutputBytes = rem
		j, err := encodeNode(doc.IntoRoot(), o, docOpts, true)
		if err != nil {
			return nil, err
		}
		c, err := canon.Canonicalize(canon.JCS, j, pl)
		if err != nil {
			return nil, fromCanon(err)
		}
		need := len(c)
		if i > 0 || frameBase == 0 {
			need += framePerDoc
		}
		if need > maxOut-used {
			return nil, &Refusal{Code: TooLarge, Offset: docOffset(doc), Message: "multi-document output exceeds max output bytes"}
		}
		used += need
		out = append(out, c)
	}
	return out, nil
}

// CanonicalizeMultiDocNDJSON loads a YAML stream of one or more documents and
// emits one LF-terminated RFC 8785 canonical JSON line per document.
func CanonicalizeMultiDocNDJSON(input []byte, o Options) ([]byte, error) {
	docs, err := canonicalizeStreamWithBudget(input, o, 0, 1)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	for _, d := range docs {
		buf.Write(d)
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

// CanonicalizeMultiDocArray loads a YAML stream of one or more documents and
// emits one RFC 8785 canonical JSON array containing every document. When
// sortSet is true, elements are sorted by their canonical bytes and duplicates
// are refused. One depth level is reserved for the outer JSON array wrapper so
// plain, --digest, --vector and --sort-set enforce identical depth limits.
func CanonicalizeMultiDocArray(input []byte, o Options, sortSet bool) ([]byte, error) {
	if o.Limits.MaxDepth < 1 {
		return nil, &Refusal{Code: TooDeep, Offset: 0, Message: "nesting exceeds max depth"}
	}
	inner := o
	inner.Limits.MaxDepth = o.Limits.MaxDepth - 1
	// Envelope is "[" + "]" (2 bytes) plus "," (1 byte) between elements.
	docs, err := canonicalizeStreamWithBudget(input, inner, 2, 1)
	if err != nil {
		return nil, err
	}
	if sortSet {
		out, err := canon.AssembleCanonicalSet(docs, projectionLimits(o.Limits))
		return out, fromCanon(err)
	}
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, d := range docs {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(d)
	}
	buf.WriteByte(']')
	return buf.Bytes(), nil
}

// projectionLimits returns the limits for the projected JSON: the input was
// already bounded by MaxBytes, so only that limit is lifted.
func projectionLimits(l canon.Limits) canon.Limits {
	l.MaxBytes = math.MaxInt
	return l
}

// fromCanon turns a canon refusal on the projected JSON into a *Refusal.
// The canon offset points into the projection, not the YAML input, so it is
// dropped.
func fromCanon(err error) error {
	if err == nil {
		return nil
	}
	var r canon.Refusal
	if errors.As(err, &r) {
		return &Refusal{Code: Code(r.Code), Offset: -1, Message: "refused after projection to JSON"}
	}
	return err
}

func fromYAMLError(e *yaml.Error, multiDoc bool) *Refusal {
	off := -1
	if loc, ok := e.Location(); ok {
		off = loc.ByteOffset
	}
	r := &Refusal{Offset: off, Message: e.Message}
	switch e.Kind {
	case yaml.ErrorKindOutputLimitExceeded:
		r.Code = TooLarge
	case yaml.ErrorKindLimitExceeded:
		switch e.Detail.Limit {
		case yaml.LimitMaxDepth:
			r.Code = TooDeep
		case yaml.LimitMaxDocuments:
			if multiDoc {
				r.Code = TooLarge
			} else {
				r.Code = MultiDocumentStream
				r.Message = "stream holds more than one document"
			}
		default:
			r.Code = TooLarge
		}
	case yaml.ErrorKindMultipleDocuments:
		r.Code = MultiDocumentStream
	case yaml.ErrorKindDuplicateKey:
		r.Code = DuplicateKey
	case yaml.ErrorKindInvalidKey:
		// A NaN key: a float key, which is never a string.
		r.Code = NonStringKey
	case yaml.ErrorKindType:
		switch e.Detail.Found {
		case "non_string_key":
			r.Code = NonStringKey
		case "noncharacter":
			r.Code = Noncharacter
		default:
			r.Code = InvalidYAML
		}
	case yaml.ErrorKindMergeRejected:
		r.Code = MergeKeyRejected
	case yaml.ErrorKindUnknownTag:
		r.Code = UnsupportedTag
	case yaml.ErrorKindIntegerOutOfRange:
		r.Code = IntegerOutsideIJSON
	case yaml.ErrorKindFloatOutOfRange:
		r.Code = NonFiniteNumber
	case yaml.ErrorKindInvalidUtf8:
		r.Code = InvalidUTF8
	default:
		r.Code = InvalidYAML
	}
	if r.Message == "" {
		r.Message = string(e.Kind)
	}
	return r
}

func docOffset(d yaml.Document) int {
	if s, ok := d.IntoRoot().Span(); ok {
		return s.Start.ByteOffset
	}
	return -1
}

func nodeOffset(n yaml.Node) int {
	if s, ok := n.Span(); ok {
		return s.Start.ByteOffset
	}
	return -1
}

// IsNoncharacter reports whether r is one of the 66 Unicode noncharacters
// (U+FDD0..U+FDEF and U+nFFFE, U+nFFFF for planes 0 through 16).
func IsNoncharacter(r rune) bool {
	return (r >= 0xFDD0 && r <= 0xFDEF) || (r >= 0 && r <= utf8.MaxRune && r&0xFFFE == 0xFFFE)
}

func atLeast1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func satAdd(a, b int) int {
	if a > math.MaxInt-b {
		return math.MaxInt
	}
	return a + b
}

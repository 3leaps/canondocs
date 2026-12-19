// SPDX-License-Identifier: MIT OR Apache-2.0

package yamljcs

import (
	"errors"
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/3leaps/canonprims/canon"
	"github.com/3leaps/yamlprims/yaml"
)

func TestNoncharacterSet(t *testing.T) {
	n := 0
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if IsNoncharacter(r) {
			n++
			low := r & 0xFFFF
			if !(r >= 0xFDD0 && r <= 0xFDEF) && low != 0xFFFE && low != 0xFFFF {
				t.Fatalf("U+%04X is not a noncharacter", r)
			}
		}
	}
	if n != 66 {
		t.Fatalf("%d noncharacters, want 66", n)
	}
	for _, r := range []rune{-1, utf8.MaxRune + 1, 0x11FFFE, 0xFDCF, 0xFDF0, 0xFFFD} {
		if IsNoncharacter(r) {
			t.Fatalf("U+%04X reported as noncharacter", r)
		}
	}
}

// Every noncharacter is refused in a value and in a key.
func TestNoncharactersRefused(t *testing.T) {
	o := Options{Limits: DefaultLimits()}
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if !IsNoncharacter(r) {
			continue
		}
		esc := []byte(`"\U` + hex8(r) + `"`)
		for _, doc := range [][]byte{esc, append(append([]byte{}, esc...), ": a"...)} {
			_, err := Canonicalize(doc, o)
			var rr *Refusal
			if !errors.As(err, &rr) || rr.Code != Noncharacter {
				t.Fatalf("%s: %v", doc, err)
			}
		}
	}
}

func hex8(r rune) string {
	const digits = "0123456789ABCDEF"
	b := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		b[i] = digits[r&0xF]
		r >>= 4
	}
	return string(b)
}

func walk(t *testing.T, n yaml.Node) ([]byte, error) {
	t.Helper()
	o := Options{Limits: DefaultLimits()}
	return encodeNode(n, o, LoadOptions(o), false)
}

func code(err error) Code {
	var r *Refusal
	if errors.As(err, &r) {
		return r.Code
	}
	return ""
}

// The loader rejects unknown tags itself; the walker refuses any Tagged node
// that reaches it, as a value or as a key.
func TestWalkerRefusesTagged(t *testing.T) {
	tagged := yaml.NewSyntheticNode(yaml.TaggedValue(yaml.NewTagged(
		yaml.NewTag("!foo", "!", "foo"), yaml.NewSyntheticNode(yaml.StringValue("x")))))
	if _, err := walk(t, tagged); code(err) != UnsupportedTag {
		t.Fatalf("value: %v", err)
	}
	m := yaml.NewMapping()
	if ie := m.InsertNew(tagged, yaml.NewSyntheticNode(yaml.NullValue())); ie != nil {
		t.Fatal(ie)
	}
	if _, err := walk(t, yaml.NewSyntheticNode(yaml.MappingValue(m))); code(err) != UnsupportedTag {
		t.Fatalf("key: %v", err)
	}
}

func TestWalkerIntegers(t *testing.T) {
	for _, tc := range []struct {
		i  yaml.Integer
		ok bool
	}{
		{yaml.IntegerFromInt64(1<<53 - 1), true},
		{yaml.IntegerFromInt64(-(1<<53 - 1)), true},
		{yaml.IntegerFromInt64(0), true},
		{yaml.IntegerFromInt64(1 << 53), false},
		{yaml.IntegerFromInt64(-(1 << 53)), false},
		{yaml.IntegerFromInt64(math.MinInt64), false},
		{yaml.IntegerFromInt64(math.MaxInt64), false},
		{yaml.IntegerFromUint64(math.MaxUint64), false},
		{yaml.IntegerFromUint128(1, 0), false},
		{yaml.IntegerFromInt128(-1, 0), false},
	} {
		out, err := walk(t, yaml.NewSyntheticNode(yaml.IntValue(tc.i)))
		if tc.ok != (err == nil) {
			t.Fatalf("%s: %q %v", tc.i, out, err)
		}
		if !tc.ok && code(err) != IntegerOutsideIJSON {
			t.Fatalf("%s: %v", tc.i, err)
		}
		if tc.ok && string(out) != tc.i.String() {
			t.Fatalf("%s: %q", tc.i, out)
		}
	}
}

func TestWalkerFloats(t *testing.T) {
	// Expected values are the ECMAScript Number::toString spellings.
	for _, tc := range []struct {
		f    float64
		want string
	}{
		{0.1, "0.1"},
		{1e-7, "1e-7"},
		{2.5e-5, "0.000025"},
		{5e-324, "5e-324"},
		{math.MaxFloat64, "1.7976931348623157e+308"},
		{-math.MaxFloat64, "-1.7976931348623157e+308"},
		{1e21, "1e+21"},
		{1e20, "100000000000000000000"},
		{123456, "123456"},
		{1.0, "1"},
		{math.Copysign(0, -1), "0"},
		{0.30000000000000004, "0.30000000000000004"},
	} {
		out, err := walk(t, yaml.NewSyntheticNode(yaml.FloatValue(tc.f)))
		if err != nil {
			t.Fatal(err)
		}
		got, err := canon.Canonicalize(canon.JCS, out, canon.DefaultLimits())
		if err != nil || string(got) != tc.want {
			t.Fatalf("%v: emitted %q, canonical %q %v, want %q", tc.f, out, got, err, tc.want)
		}
	}
	for _, f := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := walk(t, yaml.NewSyntheticNode(yaml.FloatValue(f))); code(err) != NonFiniteNumber {
			t.Fatalf("%v: %v", f, err)
		}
	}
}

func TestWalkerStringEscapes(t *testing.T) {
	out, err := walk(t, yaml.NewSyntheticNode(yaml.StringValue("a\"\\\x00\x1f\x7f é")))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "\"a\\\"\\\\\\u0000\\u001f\x7f é\"" {
		t.Fatalf("%q", out)
	}
	// The walker refuses noncharacters itself, in values and in keys.
	if _, err := walk(t, yaml.NewSyntheticNode(yaml.StringValue("a\U0010FFFF"))); code(err) != Noncharacter {
		t.Fatalf("noncharacter value: %v", err)
	}
	m := yaml.NewMapping()
	if ie := m.InsertNew(yaml.NewSyntheticNode(yaml.StringValue("\uFDD0")), yaml.NewSyntheticNode(yaml.NullValue())); ie != nil {
		t.Fatal(ie)
	}
	if _, err := walk(t, yaml.NewSyntheticNode(yaml.MappingValue(m))); code(err) != Noncharacter {
		t.Fatalf("noncharacter key: %v", err)
	}
	if _, err := walk(t, yaml.NewSyntheticNode(yaml.StringValue("\xff"))); code(err) != InvalidUTF8 {
		t.Fatalf("invalid utf-8: %v", err)
	}
}

// Loader options are valid for every limit, including 0 and huge values.
func TestLoadOptionsValid(t *testing.T) {
	for _, v := range []int{0, 1, 64, 255, 256, 1 << 20, math.MaxInt} {
		o := Options{Limits: canon.Limits{MaxBytes: v, MaxDepth: v, MaxObjectMembers: v, MaxStringBytes: v}}
		y := LoadOptions(o)
		if err := y.Validate(); err != nil {
			t.Fatalf("%d: %v", v, err)
		}
		if y.UnknownTags != yaml.UnknownTagsReject || y.MergeKeys != yaml.MergeKeysReject {
			t.Fatalf("%d: policy %v %v", v, y.UnknownTags, y.MergeKeys)
		}
	}
	if LoadOptions(Options{Limits: DefaultLimits(), AllowMergeKeys: true}).MergeKeys != yaml.MergeKeysApply {
		t.Fatal("merge keys not applied")
	}
}

func TestMaxBytesBoundsInputOnly(t *testing.T) {
	// "[a]" (3 bytes) projects to ["a"] (5 bytes): accepted at max-bytes 3.
	o := Options{Limits: DefaultLimits()}
	o.Limits.MaxBytes = 3
	if out, err := Canonicalize([]byte("[a]"), o); err != nil || string(out) != `["a"]` {
		t.Fatalf("%q %v", out, err)
	}
	if out, err := SortCanonicalSet([]byte("[b, a]"), Options{Limits: canon.Limits{MaxBytes: 6, MaxDepth: 64, MaxObjectMembers: 10, MaxStringBytes: 10}}); err != nil || string(out) != `["a","b"]` {
		t.Fatalf("set: %q %v", out, err)
	}
	o.Limits.MaxBytes = 2
	if _, err := Canonicalize([]byte("[a]"), o); code(err) != TooLarge {
		t.Fatalf("input over max-bytes: %v", err)
	}
}

func TestAliasBombRefused(t *testing.T) {
	// Each level repeats the previous one ten times: 10^9 leaves if expanded.
	doc := "a: &a [x, x, x, x, x, x, x, x, x, x]\n"
	prev := "a"
	for _, n := range []string{"b", "c", "d", "e", "f", "g", "h", "i"} {
		doc += n + ": &" + n + " [" + strings.Repeat("*"+prev+", ", 9) + "*" + prev + "]\n"
		prev = n
	}
	if len(doc) > 1024 {
		t.Fatalf("bomb is %d bytes", len(doc))
	}
	_, err := Canonicalize([]byte(doc), Options{Limits: DefaultLimits()})
	if code(err) != TooLarge {
		t.Fatalf("%v", err)
	}
}

func TestZeroLimitsPreChecks(t *testing.T) {
	o := Options{Limits: DefaultLimits()}
	o.Limits.MaxDepth = 0
	if _, err := ToJSON([]byte("[1]"), o); code(err) != TooDeep {
		t.Fatalf("MaxDepth=0 sequence: %v", err)
	}
	if _, err := ToJSON([]byte("a: 1"), o); code(err) != TooDeep {
		t.Fatalf("MaxDepth=0 mapping: %v", err)
	}
	if out, err := ToJSON([]byte("42"), o); err != nil || string(out) != "42" {
		t.Fatalf("MaxDepth=0 scalar: %q %v", out, err)
	}

	o2 := Options{Limits: DefaultLimits()}
	o2.Limits.MaxStringBytes = 0
	if _, err := ToJSON([]byte(`"a"`), o2); code(err) != TooLarge {
		t.Fatalf("MaxStringBytes=0 non-empty string: %v", err)
	}
	if _, err := ToJSON([]byte(`["a"]`), o2); code(err) != TooLarge {
		t.Fatalf("MaxStringBytes=0 nested string: %v", err)
	}
	if _, err := ToJSON([]byte(`a: 1`), o2); code(err) != TooLarge {
		t.Fatalf("MaxStringBytes=0 mapping key: %v", err)
	}
	if out, err := ToJSON([]byte(`""`), o2); err != nil || string(out) != `""` {
		t.Fatalf("MaxStringBytes=0 empty string: %q %v", out, err)
	}

	o3 := Options{Limits: DefaultLimits()}
	o3.Limits.MaxObjectMembers = 0
	if _, err := ToJSON([]byte(`a: 1`), o3); code(err) != TooLarge {
		t.Fatalf("MaxObjectMembers=0 1-entry mapping: %v", err)
	}
	if _, err := ToJSON([]byte(`[{a: 1}]`), o3); code(err) != TooLarge {
		t.Fatalf("MaxObjectMembers=0 nested mapping: %v", err)
	}
	if out, err := ToJSON([]byte(`{}`), o3); err != nil || string(out) != `{}` {
		t.Fatalf("MaxObjectMembers=0 empty mapping: %q %v", out, err)
	}
}

func TestOutputLimitExceededMapsToTooLarge(t *testing.T) {
	// Verify yaml.ErrorKindOutputLimitExceeded maps to TooLarge in both
	// single-document and multi-document modes.
	yerr := &yaml.Error{Kind: yaml.ErrorKindOutputLimitExceeded, Message: "output exceeds max_output_bytes"}
	if r := fromYAMLError(yerr, false); r.Code != TooLarge {
		t.Fatalf("single-doc output limit: got %v, want too_large", r.Code)
	}
	if r := fromYAMLError(yerr, true); r.Code != TooLarge {
		t.Fatalf("multi-doc output limit: got %v, want too_large", r.Code)
	}
	// Exercise EncodeIJSONWith hitting MaxOutputBytes directly.
	o := Options{Limits: DefaultLimits()}
	yopts := LoadOptions(o)
	yopts.Limits.MaxOutputBytes = 4
	if _, err := encodeNode(yaml.NewSyntheticNode(yaml.StringValue("hello")), o, yopts, false); code(err) != TooLarge {
		t.Fatalf("encodeNode MaxOutputBytes: %v", err)
	}
}

func TestMultiDocArrayDepthAccounting(t *testing.T) {
	// MaxDepth=0: outer array wrapper itself is depth 1 -> refused.
	o0 := Options{Limits: DefaultLimits()}
	o0.Limits.MaxDepth = 0
	for _, sortSet := range []bool{false, true} {
		if _, err := CanonicalizeMultiDocArray([]byte("1\n"), o0, sortSet); code(err) != TooDeep {
			t.Fatalf("MaxDepth=0 sortSet=%v: %v", sortSet, err)
		}
	}

	// MaxDepth=1: scalar doc fits inside depth-1 array; sequence doc is depth 2 -> refused.
	o1 := Options{Limits: DefaultLimits()}
	o1.Limits.MaxDepth = 1
	for _, sortSet := range []bool{false, true} {
		out, err := CanonicalizeMultiDocArray([]byte("---\n1\n---\n2\n"), o1, sortSet)
		if err != nil || string(out) != "[1,2]" {
			t.Fatalf("MaxDepth=1 scalars sortSet=%v: %q %v", sortSet, out, err)
		}
		if _, err := CanonicalizeMultiDocArray([]byte("---\n[1]\n"), o1, sortSet); code(err) != TooDeep {
			t.Fatalf("MaxDepth=1 nested seq sortSet=%v: %v", sortSet, err)
		}
	}
}

func TestMultiDocAggregateOutputBudget(t *testing.T) {
	// Two 1-byte scalars "[1,2]" need 5 bytes with array framing, or 4 bytes in NDJSON.
	// Exceeding the aggregate output budget must return TooLarge.
	o := Options{Limits: DefaultLimits()}
	if _, err := canonicalizeStreamWithBudget([]byte("---\n1\n---\n2\n"), o, yaml.DefaultIJSONMaxOutputBytes, 1); code(err) != TooLarge {
		t.Fatalf("exceeded aggregate budget: %v", err)
	}
}

func TestBlockScalarEOFSemanticsV040(t *testing.T) {
	o := Options{Limits: DefaultLimits()}
	// Clip chomping with no final line break (spec-v1.9 §7.2 / YAML 1.2.2 [165]).
	out, err := Canonicalize([]byte("k: |\n  x"), o)
	if err != nil || string(out) != `{"k":"x"}` {
		t.Fatalf("clip EOF: %q %v", out, err)
	}
	// Blank content line at EOF with no final line break (YAML 1.2.2 [171]).
	out, err = Canonicalize([]byte("k: |\n  x\n   "), o)
	if err != nil || string(out) != `{"k":"x\n "}` {
		t.Fatalf("blank-line EOF: %q %v", out, err)
	}
	// Keep chomping whose only break is the header's, followed by spaces at EOF.
	out, err = Canonicalize([]byte("k: |+\n   "), o)
	if err != nil || string(out) != `{"k":""}` {
		t.Fatalf("keep spaces EOF: %q %v", out, err)
	}
	// Block scalar terminated by a trailing line break is unchanged.
	out, err = Canonicalize([]byte("k: |\n  x\n"), o)
	if err != nil || string(out) != `{"k":"x\n"}` {
		t.Fatalf("clip with LF: %q %v", out, err)
	}
}

func TestMultiDocStream(t *testing.T) {
	o := Options{Limits: DefaultLimits()}
	stream := []byte("---\nb: 2\na: 1\n---\nkind: Policy\nname: alpha\n")

	// Default single-document mode still refuses multi-document streams.
	if _, err := Canonicalize(stream, o); code(err) != MultiDocumentStream {
		t.Fatalf("default multi-doc: %v", err)
	}

	ndjson, err := CanonicalizeMultiDocNDJSON(stream, o)
	if err != nil {
		t.Fatal(err)
	}
	wantNDJSON := "{\"a\":1,\"b\":2}\n{\"kind\":\"Policy\",\"name\":\"alpha\"}\n"
	if string(ndjson) != wantNDJSON {
		t.Fatalf("ndjson: got %q, want %q", ndjson, wantNDJSON)
	}

	arr, err := CanonicalizeMultiDocArray(stream, o, false)
	if err != nil {
		t.Fatal(err)
	}
	wantArr := `[{"a":1,"b":2},{"kind":"Policy","name":"alpha"}]`
	if string(arr) != wantArr {
		t.Fatalf("array: got %q, want %q", arr, wantArr)
	}

	// Sorted set orders documents by canonical bytes and refuses duplicates.
	unsorted := []byte("---\nz: 1\n---\na: 1\n")
	setOut, err := CanonicalizeMultiDocArray(unsorted, o, true)
	if err != nil || string(setOut) != `[{"a":1},{"z":1}]` {
		t.Fatalf("sort-set: %q %v", setOut, err)
	}
	dup := []byte("---\na: 1\n---\na: 1\n")
	if _, err := CanonicalizeMultiDocArray(dup, o, true); code(err) != Code(canon.DuplicateSetElement) {
		t.Fatalf("sort-set dup: %v", err)
	}

	// Empty stream is still refused in multi-doc mode.
	if _, err := CanonicalizeMultiDocNDJSON([]byte("# comment only\n"), o); code(err) != EmptyStream {
		t.Fatalf("empty stream ndjson: %v", err)
	}
	if _, err := CanonicalizeMultiDocArray([]byte(""), o, false); code(err) != EmptyStream {
		t.Fatalf("empty stream array: %v", err)
	}
}

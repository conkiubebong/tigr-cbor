// Differential harness: tigr_cbor against github.com/fxamacker/cbor/v2.
// Usage: diffgo <workdir>   (reads cases.txt, cases_len.txt, edge.txt, edge_utf8.txt;
// writes go_cases.txt, go_edge.txt, go_edge_utf8.txt).
//
// Go maps are unordered, so every notation dump here sorts map entries by their text, on both the
// expected and the decoded side. Cases Go cannot represent (simple values, unhashable or duplicate
// map keys, NaN/float map keys) are skipped and counted.
package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
)

type node struct {
	k     byte // N T F i u m d s b A M X
	i     int64
	u     uint64 // u, m argument, d bits, X tag
	s     []byte
	items []*node
	keys  []*node
}

var errSkip = errors.New("skip")

type parser struct {
	toks []string
	pos  int
}

func (p *parser) value() (*node, error) {
	if p.pos >= len(p.toks) {
		return nil, errors.New("eof")
	}
	t := p.toks[p.pos]
	p.pos++
	if t == "" {
		return nil, errors.New("empty token")
	}
	c, rest := t[0], t[1:]
	n := &node{k: c}
	var err error
	switch c {
	case 'N', 'T', 'F':
	case 'P':
		return nil, errSkip
	case 'i':
		n.i, err = strconv.ParseInt(rest, 10, 64)
	case 'u', 'm', 'X':
		n.u, err = strconv.ParseUint(rest, 10, 64)
		if c == 'X' && err == nil {
			var inner *node
			inner, err = p.value()
			if err != nil {
				return nil, err
			}
			n.items = []*node{inner}
		}
	case 'd':
		n.u, err = strconv.ParseUint(rest, 16, 64)
	case 's', 'b':
		n.s, err = hex.DecodeString(rest)
	case 'A', 'M':
		var cnt int
		cnt, err = strconv.Atoi(rest)
		for j := 0; err == nil && j < cnt; j++ {
			if c == 'M' {
				var k *node
				k, err = p.value()
				if err != nil {
					return nil, err
				}
				n.keys = append(n.keys, k)
			}
			var v *node
			v, err = p.value()
			if err != nil {
				return nil, err
			}
			n.items = append(n.items, v)
		}
	default:
		err = errors.New("bad token")
	}
	if err != nil {
		return nil, err
	}
	return n, nil
}

func parseNotation(s string) (*node, error) {
	p := &parser{toks: strings.Split(s, " ")}
	n, err := p.value()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		return nil, errors.New("trailing tokens")
	}
	return n, nil
}

// dump renders a node with map entries sorted.
func dump(n *node) string {
	var out []string
	dumpInto(n, &out)
	return strings.Join(out, " ")
}

func dumpInto(n *node, out *[]string) {
	switch n.k {
	case 'N', 'T', 'F':
		*out = append(*out, string(n.k))
	case 'i':
		*out = append(*out, "i"+strconv.FormatInt(n.i, 10))
	case 'u', 'm':
		*out = append(*out, string(n.k)+strconv.FormatUint(n.u, 10))
	case 'd':
		*out = append(*out, fmt.Sprintf("d%016x", n.u))
	case 's', 'b':
		*out = append(*out, string(n.k)+hex.EncodeToString(n.s))
	case 'A':
		*out = append(*out, "A"+strconv.Itoa(len(n.items)))
		for _, x := range n.items {
			dumpInto(x, out)
		}
	case 'M':
		*out = append(*out, "M"+strconv.Itoa(len(n.items)))
		ents := make([]string, len(n.items))
		for j := range n.items {
			ents[j] = dump(n.keys[j]) + " " + dump(n.items[j])
		}
		sort.Strings(ents)
		*out = append(*out, ents...)
	case 'X':
		*out = append(*out, "X"+strconv.FormatUint(n.u, 10))
		dumpInto(n.items[0], out)
	}
}

// toGo builds the Go value; it fails with errSkip for what Go cannot hold.
func toGo(n *node, isKey bool) (any, error) {
	switch n.k {
	case 'N':
		return nil, nil
	case 'T':
		return true, nil
	case 'F':
		return false, nil
	case 'i':
		return n.i, nil
	case 'u':
		return n.u, nil
	case 'm':
		if n.u < 1<<63 {
			return int64(-1) - int64(n.u), nil
		}
		v := new(big.Int).SetUint64(n.u)
		v.Add(v, big.NewInt(1))
		v.Neg(v)
		if isKey {
			return nil, errSkip
		}
		return *v, nil
	case 'd':
		if isKey {
			return nil, errSkip
		}
		return math.Float64frombits(n.u), nil
	case 's':
		return string(n.s), nil
	case 'b':
		if isKey {
			return nil, errSkip
		}
		if n.s == nil {
			return []byte{}, nil
		}
		return n.s, nil
	case 'A':
		if isKey {
			return nil, errSkip
		}
		arr := make([]any, 0, len(n.items))
		for _, x := range n.items {
			v, err := toGo(x, false)
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		return arr, nil
	case 'M':
		if isKey {
			return nil, errSkip
		}
		m := make(map[any]any, len(n.items))
		seen := map[string]bool{}
		for j := range n.items {
			ks := dump(n.keys[j])
			if seen[ks] {
				return nil, errSkip
			}
			seen[ks] = true
			k, err := toGo(n.keys[j], true)
			if err != nil {
				return nil, err
			}
			v, err := toGo(n.items[j], false)
			if err != nil {
				return nil, err
			}
			m[k] = v
		}
		return m, nil
	case 'X':
		if isKey {
			return nil, errSkip
		}
		c, err := toGo(n.items[0], false)
		if err != nil {
			return nil, err
		}
		return cbor.Tag{Number: n.u, Content: c}, nil
	}
	return nil, errSkip
}

// fromGo renders a decoded value (maps sorted); ok=false for values the notation cannot express.
func fromGo(v any) (string, bool) {
	var out []string
	ok := fromGoInto(v, &out)
	return strings.Join(out, " "), ok
}

func fromGoInto(v any, out *[]string) bool {
	switch x := v.(type) {
	case nil:
		*out = append(*out, "N")
	case bool:
		if x {
			*out = append(*out, "T")
		} else {
			*out = append(*out, "F")
		}
	case int64:
		*out = append(*out, "i"+strconv.FormatInt(x, 10))
	case uint64:
		if x <= math.MaxInt64 {
			*out = append(*out, "i"+strconv.FormatUint(x, 10))
		} else {
			*out = append(*out, "u"+strconv.FormatUint(x, 10))
		}
	case big.Int:
		return fromBig(&x, out)
	case *big.Int:
		return fromBig(x, out)
	case float64:
		*out = append(*out, fmt.Sprintf("d%016x", math.Float64bits(x)))
	case string:
		*out = append(*out, "s"+hex.EncodeToString([]byte(x)))
	case cbor.ByteString:
		*out = append(*out, "b"+hex.EncodeToString([]byte(x)))
	case []byte:
		*out = append(*out, "b"+hex.EncodeToString(x))
	case []any:
		*out = append(*out, "A"+strconv.Itoa(len(x)))
		for _, e := range x {
			if !fromGoInto(e, out) {
				return false
			}
		}
	case map[any]any:
		*out = append(*out, "M"+strconv.Itoa(len(x)))
		ents := make([]string, 0, len(x))
		for k, e := range x {
			ks, ok := fromGo(k)
			if !ok {
				return false
			}
			es, ok := fromGo(e)
			if !ok {
				return false
			}
			ents = append(ents, ks+" "+es)
		}
		sort.Strings(ents)
		*out = append(*out, ents...)
	case cbor.Tag:
		*out = append(*out, "X"+strconv.FormatUint(x.Number, 10))
		return fromGoInto(x.Content, out)
	case time.Time:
		*out = append(*out, "?time")
		return false
	default:
		*out = append(*out, fmt.Sprintf("?%T", v))
		return false
	}
	return true
}

func fromBig(x *big.Int, out *[]string) bool {
	lo := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 64)) // -2^64
	hi := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	if x.Cmp(lo) < 0 || x.Cmp(hi) > 0 {
		*out = append(*out, "?bignum")
		return false
	}
	switch {
	case x.IsInt64():
		*out = append(*out, "i"+x.String())
	case x.Sign() > 0:
		*out = append(*out, "u"+x.String())
	default:
		m := new(big.Int).Neg(x)
		m.Sub(m, big.NewInt(1))
		*out = append(*out, "m"+m.String())
	}
	return true
}

// Cases whose Go results differ for documented reasons: tags 0/1 (decoded to time.Time), 2/3
// (decoded to big.Int), 55799 (self-describe tag dropped), signalling NaN (quieted when narrowed).
func knownDifference(note string) bool {
	for _, t := range strings.Split(note, " ") {
		switch t {
		case "X0", "X1", "X2", "X3", "X55799":
			return true
		}
		if len(t) == 17 && t[0] == 'd' {
			b, _ := strconv.ParseUint(t[1:], 16, 64)
			f := math.Float64frombits(b)
			if math.IsNaN(f) && (b>>51)&1 == 0 {
				return true
			}
		}
	}
	return false
}

type cat struct {
	name          string
	checks, bad   int
	known, skipped int
}

func (c *cat) report(ok bool, line int, known bool, msg func() string) {
	c.checks++
	if ok {
		return
	}
	if known {
		c.known++
		return
	}
	c.bad++
	if c.bad <= 20 {
		m := msg()
		if len(m) > 400 {
			m = m[:400]
		}
		fmt.Printf("GO MISMATCH %s line %d: %s\n", c.name, line, m)
	}
}

func (c *cat) summary() {
	fmt.Printf("GO SUMMARY %s checks=%d mismatches=%d known_library_differences=%d skipped=%d\n", c.name, c.checks, c.bad, c.known, c.skipped)
}

func hexDiff(a, b string) string {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	cut := func(s string) string {
		from := n - 8
		if from < 0 {
			from = 0
		}
		to := from + 40
		if to > len(s) {
			to = len(s)
		}
		if from > len(s) {
			from = len(s)
		}
		return s[from:to]
	}
	return fmt.Sprintf("first differing hex digit %d: tigr ..%s go ..%s", n, cut(a), cut(b))
}

func tokenDiff(a, b string) string {
	ta, tb := strings.Split(a, " "), strings.Split(b, " ")
	for i := 0; i < len(ta) || i < len(tb); i++ {
		x, y := "<end>", "<end>"
		if i < len(ta) {
			x = ta[i]
		}
		if i < len(tb) {
			y = tb[i]
		}
		if x != y {
			if len(x) > 40 {
				x = x[:40]
			}
			if len(y) > 40 {
				y = y[:40]
			}
			return fmt.Sprintf("token %d: expected %s got %s", i, x, y)
		}
	}
	return "equal"
}

func mustMode[T any](m T, err error) T {
	if err != nil {
		panic(err)
	}
	return m
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: diffgo <workdir>")
		os.Exit(2)
	}
	work := os.Args[1]

	// Encoders. The Tigr NaN policy keeps payloads, so NaNConvertPreserveSignal replaces the 0x7e00 conversion.
	coreOpts := cbor.CoreDetEncOptions()
	coreOpts.NaNConvert = cbor.NaNConvertPreserveSignal
	canOpts := cbor.CanonicalEncOptions()
	canOpts.NaNConvert = cbor.NaNConvertPreserveSignal
	prefOpts := cbor.EncOptions{Sort: cbor.SortNone, ShortestFloat: cbor.ShortestFloat16, NaNConvert: cbor.NaNConvertPreserveSignal, InfConvert: cbor.InfConvertFloat16}
	encCore := mustMode(coreOpts.EncMode())
	encCan := mustMode(canOpts.EncMode())
	encPref := mustMode(prefOpts.EncMode())

	// Decoder: indefinite lengths allowed, arbitrary nesting up to Tigr's default of 128, same item limit.
	decOpts := cbor.DecOptions{
		DefaultMapType:   nil,
		MaxNestedLevels:  128,
		MaxArrayElements: 16777216,
		MaxMapPairs:      16777216,
		IndefLength:      cbor.IndefLengthAllowed,
		IntDec:           cbor.IntDecConvertSignedOrBigInt,
		DupMapKey:        cbor.DupMapKeyQuiet,
		UTF8:             cbor.UTF8RejectInvalid,
	}
	decOpts.DefaultMapType = reflectMapType()
	dm := mustMode(decOpts.DecMode())

	readLines := func(name string) []string {
		b, err := os.ReadFile(work + "/" + name)
		if err != nil {
			panic(err)
		}
		s := string(b)
		s = strings.TrimSuffix(s, "\n")
		return strings.Split(s, "\n")
	}

	cases := readLines("cases.txt")
	lenCases := readLines("cases_len.txt")
	var goCases strings.Builder
	encCoreCat := &cat{name: "enc_core"}
	encLenCat := &cat{name: "enc_lenfirst"}
	encPrefCat := &cat{name: "enc_preferred"}
	decCoreCat := &cat{name: "dec_core"}
	decPrefCat := &cat{name: "dec_preferred"}
	for i, line := range cases {
		cols := strings.Split(line, "\t")
		note, pref, core := cols[0], cols[1], cols[2]
		lenCols := strings.Split(lenCases[i], "\t")
		lenfirst := lenCols[1]
		n, err := parseNotation(note)
		var gv any
		if err == nil {
			gv, err = toGo(n, false)
		}
		if err != nil {
			encCoreCat.skipped++
			goCases.WriteString("-\t-\n")
			continue
		}
		want := dump(n)
		coreHex, lenHex := "-", "-"
		if b, err := encCore.Marshal(gv); err == nil {
			coreHex = hex.EncodeToString(b)
		}
		if b, err := encCan.Marshal(gv); err == nil {
			lenHex = hex.EncodeToString(b)
		}
		goCases.WriteString(coreHex + "\t" + lenHex + "\n")
		if core != "-" {
			encCoreCat.report(coreHex == core, i+1, knownDifference(note), func() string { return trunc(note) + "\n  " + hexDiff(core, coreHex) })
		}
		if lenfirst != "-" {
			encLenCat.report(lenHex == lenfirst, i+1, knownDifference(note), func() string { return trunc(note) + "\n  " + hexDiff(lenfirst, lenHex) })
		}
		// Unsorted preferred encoding is comparable only when no map has two entries.
		if pref != "-" && !strings.Contains(note, "M2") && !hasBigMap(n) {
			ph := "ERR"
			if b, err := encPref.Marshal(gv); err == nil {
				ph = hex.EncodeToString(b)
			}
			encPrefCat.report(ph == pref, i+1, knownDifference(note), func() string { return trunc(note) + "\n  " + hexDiff(pref, ph) })
		}
		// Decode Tigr's bytes.
		for _, h := range []struct {
			cat *cat
			hex string
		}{{decPrefCat, pref}, {decCoreCat, core}} {
			if h.hex == "-" {
				continue
			}
			b, _ := hex.DecodeString(h.hex)
			var out any
			rest, err := dm.UnmarshalFirst(b, &out)
			got, ok := "", false
			if err == nil && len(rest) == 0 {
				got, ok = fromGo(out)
			}
			okc := err == nil && len(rest) == 0 && ok && got == want
			hh := h
			h.cat.report(okc, i+1, knownDifference(note) || hasBigKey(n), func() string {
				if err != nil {
					return trunc(note) + "\n  decode error: " + err.Error()
				}
				return trunc(note) + "\n  " + tokenDiff(want, got) + " (" + hh.hex[:min(len(hh.hex), 20)] + ")"
			})
		}
	}
	os.WriteFile(work+"/go_cases.txt", []byte(goCases.String()), 0o644)
	fmt.Printf("GO INFO cases skipped (simple values, unhashable/duplicate/float map keys): %d of %d\n", encCoreCat.skipped, len(cases))
	for _, c := range []*cat{encCoreCat, encLenCat, encPrefCat, decPrefCat, decCoreCat} {
		c.summary()
	}

	// Decisions on edge inputs.
	for _, f := range [][2]string{{"edge.txt", "go_edge.txt"}, {"edge_utf8.txt", "go_edge_utf8.txt"}} {
		var o strings.Builder
		okN, errN := 0, 0
		for _, line := range readLines(f[0]) {
			b, err := hex.DecodeString(line)
			if err != nil {
				o.WriteString("ERR\n")
				errN++
				continue
			}
			var out any
			rest, err := dm.UnmarshalFirst(b, &out)
			if err != nil || len(rest) != 0 {
				o.WriteString("ERR\n")
				errN++
				continue
			}
			s, _ := fromGo(out)
			o.WriteString("OK\t" + s + "\n")
			okN++
		}
		os.WriteFile(work+"/"+f[1], []byte(o.String()), 0o644)
		fmt.Printf("GO INFO %s decisions: ok=%d err=%d\n", f[0], okN, errN)
	}
	_ = bytes.MinRead
}

func trunc(s string) string {
	if len(s) > 60 {
		return s[:60]
	}
	return s
}

func hasBigMap(n *node) bool {
	if n.k == 'M' && len(n.items) > 1 {
		return true
	}
	for _, x := range n.items {
		if hasBigMap(x) {
			return true
		}
	}
	return false
}

func reflectMapType() reflect.Type { return reflect.TypeOf(map[any]any{}) }

// Go cannot use a big.Int as a map key, so keys above the int64 range fail to decode into interface{}.
func hasBigKey(n *node) bool {
	for _, k := range n.keys {
		if k.k == 'u' || k.k == 'm' {
			return true
		}
	}
	for _, x := range n.items {
		if hasBigKey(x) {
			return true
		}
	}
	return false
}

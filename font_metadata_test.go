package makereport

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"unicode/utf16"
)

// --- synthetic SFNT builders -------------------------------------------
//
// These build the minimum viable tables ParseFontMetadata actually reads
// (head/OS2/name/fvar) so parser edge cases can be tested without shipping
// full, valid glyph data. Tables are padded past their minimum length so the
// WOFF test below gets a compression ratio zlib can actually shrink.

func writeUint16(buf *bytes.Buffer, v uint16) {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	buf.Write(b[:])
}

func writeUint32(buf *bytes.Buffer, v uint32) {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	buf.Write(b[:])
}

func buildHeadTable(italic bool) []byte {
	head := make([]byte, 128)
	var macStyle uint16
	if italic {
		macStyle |= 0x0002
	}
	binary.BigEndian.PutUint16(head[44:46], macStyle)
	return head
}

func buildOS2Table(weight int, italic bool) []byte {
	os2 := make([]byte, 128)
	binary.BigEndian.PutUint16(os2[4:6], uint16(weight))
	var fsSelection uint16
	if italic {
		fsSelection |= 0x0001
	}
	binary.BigEndian.PutUint16(os2[62:64], fsSelection)
	return os2
}

type nameTestRecord struct {
	platformID uint16
	nameID     uint16
	value      string
}

func encodeUTF16BE(s string) []byte {
	units := utf16.Encode([]rune(s))
	out := make([]byte, len(units)*2)
	for i, u := range units {
		binary.BigEndian.PutUint16(out[i*2:i*2+2], u)
	}
	return out
}

func buildNameTable(records []nameTestRecord) []byte {
	recordArea := new(bytes.Buffer)
	stringArea := new(bytes.Buffer)
	for _, r := range records {
		var encoded []byte
		if r.platformID == 1 {
			encoded = []byte(r.value)
		} else {
			encoded = encodeUTF16BE(r.value)
		}
		writeUint16(recordArea, r.platformID)
		writeUint16(recordArea, 1) // encodingID, unread by parser
		writeUint16(recordArea, 0) // languageID, unread by parser
		writeUint16(recordArea, r.nameID)
		writeUint16(recordArea, uint16(len(encoded)))
		writeUint16(recordArea, uint16(stringArea.Len()))
		stringArea.Write(encoded)
	}

	header := new(bytes.Buffer)
	writeUint16(header, 0) // format
	writeUint16(header, uint16(len(records)))
	writeUint16(header, uint16(6+recordArea.Len())) // stringOffset

	out := new(bytes.Buffer)
	out.Write(header.Bytes())
	out.Write(recordArea.Bytes())
	out.Write(stringArea.Bytes())
	return out.Bytes()
}

func buildFvarTable(minWeight, maxWeight int) []byte {
	header := new(bytes.Buffer)
	writeUint32(header, 0x00010000) // version
	writeUint16(header, 16)         // offsetToAxes
	writeUint16(header, 2)          // reserved
	writeUint16(header, 1)          // axisCount
	writeUint16(header, 20)         // axisSize
	writeUint16(header, 0)          // instanceCount
	writeUint16(header, 4)          // instanceSize

	axis := new(bytes.Buffer)
	axis.WriteString("wght")
	writeUint32(axis, uint32(minWeight)<<16)
	writeUint32(axis, uint32((minWeight+maxWeight)/2)<<16)
	writeUint32(axis, uint32(maxWeight)<<16)
	writeUint16(axis, 0) // flags
	writeUint16(axis, 0) // axisNameID

	out := new(bytes.Buffer)
	out.Write(header.Bytes())
	out.Write(axis.Bytes())
	return out.Bytes()
}

// buildSFNT assembles a table directory + concatenated table data. Checksums
// are left zeroed — ParseFontMetadata never verifies them.
func buildSFNT(tables map[string][]byte) []byte {
	tags := make([]string, 0, len(tables))
	for t := range tables {
		tags = append(tags, t)
	}
	sort.Strings(tags)

	headerSize := 12
	dirSize := len(tags) * 16
	cur := headerSize + dirSize

	type dirEntry struct {
		tag    string
		offset int
	}
	var entries []dirEntry
	data := new(bytes.Buffer)
	for _, t := range tags {
		entries = append(entries, dirEntry{t, cur})
		data.Write(tables[t])
		cur += len(tables[t])
	}

	buf := new(bytes.Buffer)
	buf.Write([]byte{0x00, 0x01, 0x00, 0x00})
	writeUint16(buf, uint16(len(tags)))
	writeUint16(buf, 0)
	writeUint16(buf, 0)
	writeUint16(buf, 0)
	for _, e := range entries {
		buf.WriteString(e.tag)
		writeUint32(buf, 0)
		writeUint32(buf, uint32(e.offset))
		writeUint32(buf, uint32(len(tables[e.tag])))
	}
	buf.Write(data.Bytes())
	return buf.Bytes()
}

type woffEntry struct {
	tag                      string
	offset, compLen, origLen int
	data                     []byte
}

// zlibCompress returns orig zlib-compressed, or orig itself when compression
// doesn't shrink it (WOFF allows storing a table raw when compLength==origLength).
func zlibCompress(orig []byte) []byte {
	var compBuf bytes.Buffer
	w := zlib.NewWriter(&compBuf)
	_, _ = w.Write(orig)
	_ = w.Close()
	if compBuf.Len() >= len(orig) {
		return orig
	}
	return compBuf.Bytes()
}

func buildWOFFEntries(tables map[string][]byte, tags []string) []woffEntry {
	entries := make([]woffEntry, 0, len(tags))
	cur := 44 + len(tags)*20
	for _, t := range tags {
		orig := tables[t]
		data := zlibCompress(orig)
		entries = append(entries, woffEntry{t, cur, len(data), len(orig), data})
		cur += len(data)
	}
	return entries
}

// buildWOFF wraps tables as a WOFF 1.0 file, zlib-compressing each table.
func buildWOFF(tables map[string][]byte) []byte {
	tags := make([]string, 0, len(tables))
	for t := range tables {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	entries := buildWOFFEntries(tables, tags)

	totalLen := 44 + len(tags)*20
	for _, e := range entries {
		totalLen += e.compLen
	}

	buf := new(bytes.Buffer)
	buf.WriteString("wOFF")
	buf.Write([]byte{0x00, 0x01, 0x00, 0x00}) // flavor
	writeUint32(buf, uint32(totalLen))
	writeUint16(buf, uint16(len(tags)))
	writeUint16(buf, 0)
	writeUint32(buf, 0)
	writeUint16(buf, 1)
	writeUint16(buf, 0)
	writeUint32(buf, 0)
	writeUint32(buf, 0)
	writeUint32(buf, 0)
	writeUint32(buf, 0)
	writeUint32(buf, 0)
	for _, e := range entries {
		buf.WriteString(e.tag)
		writeUint32(buf, uint32(e.offset))
		writeUint32(buf, uint32(e.compLen))
		writeUint32(buf, uint32(e.origLen))
		writeUint32(buf, 0)
	}
	for _, e := range entries {
		buf.Write(e.data)
	}
	return buf.Bytes()
}

// --- tests ---------------------------------------------------------------

func TestParseFontMetadata_TypographicFamilyPreferred(t *testing.T) {
	sfnt := buildSFNT(map[string][]byte{
		"head": buildHeadTable(false),
		"OS/2": buildOS2Table(400, false),
		"name": buildNameTable([]nameTestRecord{
			{platformID: 3, nameID: 1, value: "Inter 18pt Thin"},
			{platformID: 3, nameID: 16, value: "Inter"},
		}),
	})

	meta, err := ParseFontMetadata(sfnt)
	if err != nil {
		t.Fatalf("ParseFontMetadata: %v", err)
	}
	if meta.Family != "Inter" {
		t.Errorf("Family = %q, want %q (typographic family should win over legacy)", meta.Family, "Inter")
	}
	if meta.Weight != 400 {
		t.Errorf("Weight = %d, want 400", meta.Weight)
	}
	if meta.Italic {
		t.Error("Italic = true, want false")
	}
	if meta.Variable {
		t.Error("Variable = true, want false (no fvar table)")
	}
}

func TestParseFontMetadata_LegacyFamilyFallback(t *testing.T) {
	sfnt := buildSFNT(map[string][]byte{
		"head": buildHeadTable(false),
		"OS/2": buildOS2Table(700, false),
		"name": buildNameTable([]nameTestRecord{
			{platformID: 3, nameID: 1, value: "MyFont Bold"},
		}),
	})

	meta, err := ParseFontMetadata(sfnt)
	if err != nil {
		t.Fatalf("ParseFontMetadata: %v", err)
	}
	if meta.Family != "MyFont Bold" {
		t.Errorf("Family = %q, want fallback to legacy name %q", meta.Family, "MyFont Bold")
	}
	if meta.Weight != 700 {
		t.Errorf("Weight = %d, want 700", meta.Weight)
	}
}

func TestParseFontMetadata_ItalicFromOS2FsSelection(t *testing.T) {
	sfnt := buildSFNT(map[string][]byte{
		"head": buildHeadTable(false), // macStyle says non-italic
		"OS/2": buildOS2Table(400, true),
		"name": buildNameTable([]nameTestRecord{{platformID: 1, nameID: 1, value: "Lato"}}),
	})

	meta, err := ParseFontMetadata(sfnt)
	if err != nil {
		t.Fatalf("ParseFontMetadata: %v", err)
	}
	if !meta.Italic {
		t.Error("Italic = false, want true (OS/2.fsSelection italic bit should be honored)")
	}
}

func TestParseFontMetadata_MissingOS2DefaultsWeight400(t *testing.T) {
	sfnt := buildSFNT(map[string][]byte{
		"head": buildHeadTable(false),
		"name": buildNameTable([]nameTestRecord{{platformID: 1, nameID: 1, value: "NoOS2"}}),
	})

	meta, err := ParseFontMetadata(sfnt)
	if err != nil {
		t.Fatalf("ParseFontMetadata: %v", err)
	}
	if meta.Weight != 400 {
		t.Errorf("Weight = %d, want default 400 when OS/2 table is absent", meta.Weight)
	}
}

func TestParseFontMetadata_VariableFontWeightAxis(t *testing.T) {
	sfnt := buildSFNT(map[string][]byte{
		"head": buildHeadTable(false),
		"OS/2": buildOS2Table(400, false),
		"name": buildNameTable([]nameTestRecord{{platformID: 3, nameID: 16, value: "Inter"}}),
		"fvar": buildFvarTable(100, 900),
	})

	meta, err := ParseFontMetadata(sfnt)
	if err != nil {
		t.Fatalf("ParseFontMetadata: %v", err)
	}
	if !meta.Variable {
		t.Fatal("Variable = false, want true (fvar table present)")
	}
	if meta.WeightMin != 100 || meta.WeightMax != 900 {
		t.Errorf("WeightMin/Max = %d/%d, want 100/900", meta.WeightMin, meta.WeightMax)
	}
}

func TestParseFontMetadata_NoUsableFamilyErrors(t *testing.T) {
	sfnt := buildSFNT(map[string][]byte{
		"head": buildHeadTable(false),
		"OS/2": buildOS2Table(400, false),
	})

	if _, err := ParseFontMetadata(sfnt); err == nil {
		t.Fatal("expected an error when the font has no name-table family")
	}
}

func TestParseFontMetadata_WOFFDecompression(t *testing.T) {
	sfntTables := map[string][]byte{
		"head": buildHeadTable(true),
		"OS/2": buildOS2Table(700, true),
		"name": buildNameTable([]nameTestRecord{{platformID: 3, nameID: 16, value: "WoffFont"}}),
	}
	woff := buildWOFF(sfntTables)

	meta, err := ParseFontMetadata(woff)
	if err != nil {
		t.Fatalf("ParseFontMetadata: %v", err)
	}
	if meta.Family != "WoffFont" {
		t.Errorf("Family = %q, want %q", meta.Family, "WoffFont")
	}
	if meta.Weight != 700 {
		t.Errorf("Weight = %d, want 700", meta.Weight)
	}
	if !meta.Italic {
		t.Error("Italic = false, want true")
	}
}

func TestParseFontMetadata_WOFF2Unsupported(t *testing.T) {
	data := append([]byte("wOF2"), make([]byte, 40)...)
	_, err := ParseFontMetadata(data)
	if err != ErrUnsupportedFontFormat {
		t.Fatalf("err = %v, want ErrUnsupportedFontFormat", err)
	}
}

func TestParseFontMetadata_FontCollectionUnsupported(t *testing.T) {
	data := append([]byte("ttcf"), make([]byte, 40)...)
	_, err := ParseFontMetadata(data)
	if err != ErrUnsupportedFontFormat {
		t.Fatalf("err = %v, want ErrUnsupportedFontFormat", err)
	}
}

func TestParseFontMetadata_GarbageRejected(t *testing.T) {
	if _, err := ParseFontMetadata([]byte("not a font file at all")); err == nil {
		t.Fatal("expected an error for unrecognized data")
	}
	if _, err := ParseFontMetadata([]byte{0x01}); err == nil {
		t.Fatal("expected an error for a too-small file")
	}
}

// --- real-world fixtures ---------------------------------------------
//
// testdata/fonts/Lato-*.ttf are unmodified files from Google Fonts' Lato
// download (SIL Open Font License, see testdata/fonts/OFL.txt) — a sanity
// check that the hand-rolled table parsing above matches how a real font
// tool actually lays out these tables, not just how the synthetic builders
// above (mis)remember the spec.

func loadTestdataFont(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "fonts", name))
	if err != nil {
		t.Fatalf("read testdata font %s: %v", name, err)
	}
	return data
}

func TestParseFontMetadata_RealLatoFiles(t *testing.T) {
	tests := []struct {
		file       string
		wantWeight int
		wantItalic bool
	}{
		{"Lato-Regular.ttf", 400, false},
		{"Lato-Bold.ttf", 700, false},
		{"Lato-Italic.ttf", 400, true},
		{"Lato-BoldItalic.ttf", 700, true},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			meta, err := ParseFontMetadata(loadTestdataFont(t, tt.file))
			if err != nil {
				t.Fatalf("ParseFontMetadata: %v", err)
			}
			if meta.Family != "Lato" {
				t.Errorf("Family = %q, want %q", meta.Family, "Lato")
			}
			if meta.Weight != tt.wantWeight {
				t.Errorf("Weight = %d, want %d", meta.Weight, tt.wantWeight)
			}
			if meta.Italic != tt.wantItalic {
				t.Errorf("Italic = %v, want %v", meta.Italic, tt.wantItalic)
			}
			if meta.Variable {
				t.Error("Variable = true, want false (Lato statics have no fvar table)")
			}
		})
	}
}

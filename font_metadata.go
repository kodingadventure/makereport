package makereport

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"unicode/utf16"
)

// ErrUnsupportedFontFormat is returned by ParseFontMetadata for formats whose
// tables it can't read (currently WOFF2/Brotli, and TTC collections).
// Callers should fall back to a filename-based guess for these.
var ErrUnsupportedFontFormat = errors.New("makereport: unsupported font format")

// FontMetadata is a font file's identity as read from its own SFNT tables,
// not guessed from its filename.
type FontMetadata struct {
	// Family is the typographic family (name table, ID 16), falling back to
	// the legacy family (ID 1) when ID 16 is absent — this is what groups a
	// Google Fonts "static/" drop's many per-weight files back under one
	// family name instead of the per-instance names ID 1 sometimes carries.
	Family string
	// Weight is OS/2.usWeightClass (100-900). Defaults to 400 if the OS/2
	// table is missing.
	Weight int
	Italic bool
	// Variable reports whether the file has an "fvar" table.
	Variable bool
	// WeightMin/WeightMax are the "wght" axis bounds when Variable is true.
	WeightMin, WeightMax int
}

// ParseFontMetadata reads family/weight/style/variable-axis metadata
// straight from a font file's SFNT tables (name, head, OS/2, fvar). TTF, OTF,
// and WOFF (zlib-compressed tables) are supported. WOFF2 (Brotli) and TTC
// font collections return ErrUnsupportedFontFormat.
func ParseFontMetadata(data []byte) (*FontMetadata, error) {
	tables, err := sfntTables(data)
	if err != nil {
		return nil, err
	}

	meta := &FontMetadata{Weight: 400}

	if head, ok := tables["head"]; ok && len(head) >= 46 {
		macStyle := binary.BigEndian.Uint16(head[44:46])
		meta.Italic = macStyle&0x0002 != 0
	}

	if os2, ok := tables["OS/2"]; ok && len(os2) >= 64 {
		meta.Weight = int(binary.BigEndian.Uint16(os2[4:6]))
		fsSelection := binary.BigEndian.Uint16(os2[62:64])
		if fsSelection&0x0001 != 0 {
			meta.Italic = true
		}
	}

	if name, ok := tables["name"]; ok {
		meta.Family = parseFamilyName(name)
	}
	if meta.Family == "" {
		return nil, errors.New("makereport: font has no usable name-table family")
	}

	if fvar, ok := tables["fvar"]; ok {
		meta.Variable = true
		meta.WeightMin, meta.WeightMax = parseWeightAxis(fvar)
	}

	return meta, nil
}

// sfntTables dispatches on the file's magic number and returns its tables
// keyed by 4-byte tag, decompressing WOFF tables as needed.
func sfntTables(data []byte) (map[string][]byte, error) {
	if len(data) < 4 {
		return nil, errors.New("makereport: font file too small")
	}
	switch string(data[:4]) {
	case "wOFF":
		return woffTables(data)
	case "wOF2":
		return nil, ErrUnsupportedFontFormat
	case "ttcf":
		return nil, ErrUnsupportedFontFormat
	case "\x00\x01\x00\x00", "OTTO", "true", "typ1":
		return sfntDirectoryTables(data, 0)
	default:
		return nil, fmt.Errorf("makereport: unrecognized font format")
	}
}

// sfntDirectoryTables reads the standard TTF/OTF table directory starting at
// base (always 0 for a plain sfnt; WOFF stores the same 16-byte-entry shape
// after decompression is handled separately in woffTables).
func sfntDirectoryTables(data []byte, base int) (map[string][]byte, error) {
	if len(data) < base+12 {
		return nil, errors.New("makereport: truncated sfnt header")
	}
	numTables := int(binary.BigEndian.Uint16(data[base+4 : base+6]))
	tables := make(map[string][]byte, numTables)
	dirStart := base + 12
	for i := range numTables {
		entry := dirStart + i*16
		if len(data) < entry+16 {
			break
		}
		tag := string(data[entry : entry+4])
		offset := int(binary.BigEndian.Uint32(data[entry+8 : entry+12]))
		length := int(binary.BigEndian.Uint32(data[entry+12 : entry+16]))
		if offset < 0 || length < 0 || offset+length > len(data) {
			continue
		}
		tables[tag] = data[offset : offset+length]
	}
	return tables, nil
}

// woffTables reads a WOFF 1.0 table directory and inflates each
// zlib-compressed table (WOFF wraps raw sfnt tables individually, unlike
// WOFF2's whole-file Brotli stream — that's why WOFF is supported here and
// WOFF2 isn't).
func woffTables(data []byte) (map[string][]byte, error) {
	if len(data) < 44 {
		return nil, errors.New("makereport: truncated WOFF header")
	}
	numTables := int(binary.BigEndian.Uint16(data[12:14]))
	tables := make(map[string][]byte, numTables)
	dirStart := 44
	for i := range numTables {
		entry := dirStart + i*20
		if len(data) < entry+20 {
			break
		}
		tag := string(data[entry : entry+4])
		offset := int(binary.BigEndian.Uint32(data[entry+4 : entry+8]))
		compLength := int(binary.BigEndian.Uint32(data[entry+8 : entry+12]))
		origLength := int(binary.BigEndian.Uint32(data[entry+12 : entry+16]))
		if offset < 0 || compLength < 0 || offset+compLength > len(data) {
			continue
		}
		raw := data[offset : offset+compLength]
		if compLength == origLength {
			tables[tag] = raw
			continue
		}
		r, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			continue
		}
		out, err := io.ReadAll(io.LimitReader(r, int64(origLength)))
		_ = r.Close()
		if err != nil || len(out) != origLength {
			continue
		}
		tables[tag] = out
	}
	return tables, nil
}

// nameRecord is one decoded entry from the "name" table, kept only for the
// two IDs ParseFontMetadata cares about (1: legacy family, 16: typographic
// family).
type nameRecord struct {
	platformID uint16
	nameID     uint16
	value      string
}

// parseFamilyName decodes the "name" table and returns the typographic
// family (ID 16), falling back to the legacy family (ID 1). Within each ID it
// prefers a Windows-platform (3) record, decoded as UTF-16BE, over a
// Macintosh-platform (1) record decoded as Mac Roman/ASCII.
func parseFamilyName(table []byte) string {
	if v := pickNameRecord(table, 16); v != "" {
		return v
	}
	return pickNameRecord(table, 1)
}

func pickNameRecord(table []byte, wantNameID uint16) string {
	records := parseNameRecords(table, wantNameID)
	var winVal, macVal string
	for _, r := range records {
		switch r.platformID {
		case 3:
			if winVal == "" {
				winVal = r.value
			}
		case 1:
			if macVal == "" {
				macVal = r.value
			}
		}
	}
	if winVal != "" {
		return winVal
	}
	return macVal
}

func parseNameRecords(table []byte, wantNameID uint16) []nameRecord {
	if len(table) < 6 {
		return nil
	}
	count := int(binary.BigEndian.Uint16(table[2:4]))
	stringOffset := int(binary.BigEndian.Uint16(table[4:6]))
	if stringOffset > len(table) {
		return nil
	}
	strings := table[stringOffset:]

	var records []nameRecord
	for i := range count {
		rec := 6 + i*12
		if len(table) < rec+12 {
			break
		}
		platformID := binary.BigEndian.Uint16(table[rec : rec+2])
		nameID := binary.BigEndian.Uint16(table[rec+6 : rec+8])
		if nameID != wantNameID {
			continue
		}
		length := int(binary.BigEndian.Uint16(table[rec+8 : rec+10]))
		offset := int(binary.BigEndian.Uint16(table[rec+10 : rec+12]))
		if offset < 0 || offset+length > len(strings) {
			continue
		}
		raw := strings[offset : offset+length]

		var value string
		if platformID == 1 {
			value = string(raw)
		} else {
			value = decodeUTF16BE(raw)
		}
		if value == "" {
			continue
		}
		records = append(records, nameRecord{platformID: platformID, nameID: nameID, value: value})
	}
	return records
}

func decodeUTF16BE(raw []byte) string {
	if len(raw)%2 != 0 {
		raw = raw[:len(raw)-1]
	}
	units := make([]uint16, len(raw)/2)
	for i := range units {
		units[i] = binary.BigEndian.Uint16(raw[i*2 : i*2+2])
	}
	return string(utf16.Decode(units))
}

// parseWeightAxis reads the "wght" axis min/max from an "fvar" table. Returns
// a wide-open 1-999 range if the table has no "wght" axis (shouldn't happen
// for a font that otherwise identifies as variable, but keeps the CSS valid).
func parseWeightAxis(table []byte) (min, max int) {
	if len(table) < 16 {
		return 1, 999
	}
	offsetToAxes := int(binary.BigEndian.Uint16(table[4:6]))
	axisCount := int(binary.BigEndian.Uint16(table[8:10]))
	axisSize := int(binary.BigEndian.Uint16(table[10:12]))
	if axisSize < 20 {
		return 1, 999
	}
	for i := range axisCount {
		off := offsetToAxes + i*axisSize
		if len(table) < off+20 {
			break
		}
		if string(table[off:off+4]) != "wght" {
			continue
		}
		minVal := fixedToInt(int32(binary.BigEndian.Uint32(table[off+4 : off+8])))
		maxVal := fixedToInt(int32(binary.BigEndian.Uint32(table[off+12 : off+16])))
		return minVal, maxVal
	}
	return 1, 999
}

// fixedToInt truncates a 16.16 fixed-point value to its integer part —
// font-weight axis bounds are always whole numbers in practice (100, 900...).
func fixedToInt(fixed int32) int {
	return int(fixed >> 16)
}

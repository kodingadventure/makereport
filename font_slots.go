package makereport

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// fontFile is one font file discovered on disk, paired with its detected
// identity — either read from its own SFNT tables (ParseFontMetadata) or,
// when that fails (WOFF2, a corrupt file), guessed from its filename.
type fontFile struct {
	Filename string
	Path     string // absolute path to the original file on disk
	Data     []byte
	MimeType string
	Meta     FontMetadata
}

// groupByFamily buckets files by FontMetadata.Family (exact match after
// trimming). Files with no detected family are dropped by the caller before
// this runs.
func groupByFamily(files []fontFile) map[string][]fontFile {
	groups := make(map[string][]fontFile)
	for _, f := range files {
		family := strings.TrimSpace(f.Meta.Family)
		if family == "" {
			continue
		}
		groups[family] = append(groups[family], f)
	}
	return groups
}

// fontSlots is one family's files mapped onto the 4-slot Font model.
type fontSlots struct {
	Regular, Bold, Italic, BoldItalic     *fontFile
	RegularWeightRange, ItalicWeightRange string // "" when the slot isn't a variable font
	// Unmatched holds every file in the family group that got no slot:
	// intermediate weights, a second candidate for an already-filled slot,
	// or a spare variable file once another already claimed Regular/Italic.
	Unmatched []string
}

// weightBoundary is the midpoint between the Regular/Italic target (400) and
// the Bold/BoldItalic target (700): a weight maps to its closest slot.
const weightBoundary = 550

// assignSlots maps a family's files to slots: a static file at exactly
// 400/700 wins its slot outright; other weights go to whichever of
// Regular/Bold (or Italic/BoldItalic) they're numerically closer to. A
// variable font fills Regular or Italic only when no static file claims that
// slot — Bold/BoldItalic are never filled from a variable file, since our
// renderer declares one fixed weight (or range) per slot, not "pick the
// nearest instance out of this file for two different slots at once".
func assignSlots(files []fontFile) fontSlots {
	nonItalicStatic, italicStatic, regularVariable, italicVariable, extraVariable := classifyFontFiles(files)

	var out fontSlots
	out.Unmatched = append(out.Unmatched, extraVariable...)

	regularPool, boldPool := partitionByWeight(nonItalicStatic, weightBoundary)
	italicPool, boldItalicPool := partitionByWeight(italicStatic, weightBoundary)

	regularStatic, regularRest := closestTo(regularPool, 400)
	out.Bold, out.Unmatched = pickAndAppendRest(boldPool, 700, out.Unmatched)
	italicStatic2, italicRest := closestTo(italicPool, 400)
	out.BoldItalic, out.Unmatched = pickAndAppendRest(boldItalicPool, 700, out.Unmatched)

	var extra string
	out.Regular, out.RegularWeightRange, extra = pickWeightedSlot(regularStatic, regularVariable)
	out.Unmatched = appendIfNotEmpty(out.Unmatched, extra)
	out.Italic, out.ItalicWeightRange, extra = pickWeightedSlot(italicStatic2, italicVariable)
	out.Unmatched = appendIfNotEmpty(out.Unmatched, extra)

	for _, f := range regularRest {
		out.Unmatched = append(out.Unmatched, f.Filename)
	}
	for _, f := range italicRest {
		out.Unmatched = append(out.Unmatched, f.Filename)
	}

	sort.Strings(out.Unmatched)
	return out
}

// classifyFontFiles splits a family's files into non-italic/italic static
// pools plus at most one variable font per style. A second variable file for
// a style already claimed goes straight to extraUnmatched — only
// one variable file is ever used per Regular/Italic slot.
func classifyFontFiles(files []fontFile) (
	nonItalicStatic, italicStatic []fontFile,
	regularVariable, italicVariable *fontFile,
	extraUnmatched []string,
) {
	for i := range files {
		f := &files[i]
		switch {
		case f.Meta.Variable && !f.Meta.Italic:
			if regularVariable == nil {
				regularVariable = f
			} else {
				extraUnmatched = append(extraUnmatched, f.Filename)
			}
		case f.Meta.Variable && f.Meta.Italic:
			if italicVariable == nil {
				italicVariable = f
			} else {
				extraUnmatched = append(extraUnmatched, f.Filename)
			}
		case f.Meta.Italic:
			italicStatic = append(italicStatic, *f)
		default:
			nonItalicStatic = append(nonItalicStatic, *f)
		}
	}
	return nonItalicStatic, italicStatic, regularVariable, italicVariable, extraUnmatched
}

// pickWeightedSlot resolves one of Regular/Italic: a static candidate always
// wins over a variable one (a real static face is preferred when both
// exist); the loser, if any, is reported as unmatched.
func pickWeightedSlot(static, variable *fontFile) (chosen *fontFile, weightRange string, extraUnmatched string) {
	if static != nil {
		if variable != nil {
			extraUnmatched = variable.Filename
		}
		return static, "", extraUnmatched
	}
	if variable != nil {
		return variable, fmt.Sprintf("%d %d", variable.Meta.WeightMin, variable.Meta.WeightMax), ""
	}
	return nil, "", ""
}

func appendIfNotEmpty(s []string, v string) []string {
	if v == "" {
		return s
	}
	return append(s, v)
}

func pickAndAppendRest(pool []fontFile, target int, unmatched []string) (*fontFile, []string) {
	picked, rest := closestTo(pool, target)
	for _, f := range rest {
		unmatched = append(unmatched, f.Filename)
	}
	return picked, unmatched
}

func partitionByWeight(files []fontFile, boundary int) (below, above []fontFile) {
	for _, f := range files {
		if f.Meta.Weight <= boundary {
			below = append(below, f)
		} else {
			above = append(above, f)
		}
	}
	return below, above
}

// closestTo returns a pointer to the file in files whose weight is nearest
// target, plus every other file in the slice (excluded from the pick, for
// the caller to report as unmatched). Ties keep the first occurrence.
func closestTo(files []fontFile, target int) (*fontFile, []fontFile) {
	if len(files) == 0 {
		return nil, nil
	}
	bestIdx := 0
	bestDist := absInt(files[0].Meta.Weight - target)
	for i := 1; i < len(files); i++ {
		d := absInt(files[i].Meta.Weight - target)
		if d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	picked := files[bestIdx]
	rest := make([]fontFile, 0, len(files)-1)
	rest = append(rest, files[:bestIdx]...)
	rest = append(rest, files[bestIdx+1:]...)
	return &picked, rest
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// hasFontExtension reports whether filename ends in a recognized font file
// extension. Guards the filename-guessing fallback: only a file that at
// least claims to be a font is worth guessing about.
func hasFontExtension(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".ttf", ".otf", ".woff", ".woff2":
		return true
	default:
		return false
	}
}

// guessFontMetadataFromFilename is the fallback used when ParseFontMetadata
// can't read a file's tables (WOFF2, a corrupt file): family is the filename
// with its extension and any trailing style/variable-font suffix stripped;
// "bold"/"italic" substrings in the filename set weight/style. Far less
// reliable than real table data, but keeps a WOFF2 drop usable instead of
// silently discarding it.
func guessFontMetadataFromFilename(filename string) FontMetadata {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	base = strings.ReplaceAll(base, "_", " ")
	lower := strings.ToLower(base)

	meta := FontMetadata{Weight: 400}
	if strings.Contains(lower, "bold") {
		meta.Weight = 700
	}
	meta.Italic = strings.Contains(lower, "italic") || strings.Contains(lower, "oblique")

	family := base
	styleWords := []string{"bold", "italic", "regular", "oblique", "variablefont"}
	for {
		idx := strings.LastIndexAny(family, "- ")
		if idx <= 0 {
			break
		}
		tail := strings.ToLower(family[idx+1:])
		isStyleTail := false
		for _, w := range styleWords {
			if strings.Contains(tail, w) {
				isStyleTail = true
				break
			}
		}
		if !isStyleTail {
			break
		}
		family = family[:idx]
	}
	meta.Family = strings.TrimSpace(family)
	return meta
}

package makereport

import (
	"sort"
	"testing"
)

func face(filename string, weight int, italic bool) fontFile {
	return fontFile{Filename: filename, Meta: FontMetadata{Family: "X", Weight: weight, Italic: italic}}
}

func variableFace(filename string, italic bool, min, max int) fontFile {
	return fontFile{Filename: filename, Meta: FontMetadata{
		Family: "X", Weight: 400, Italic: italic, Variable: true, WeightMin: min, WeightMax: max,
	}}
}

func filenameOf(f *fontFile) string {
	if f == nil {
		return "<nil>"
	}
	return f.Filename
}

func TestAssignSlots_ExactFourSlotMatch(t *testing.T) {
	slots := assignSlots([]fontFile{
		face("Regular.ttf", 400, false),
		face("Bold.ttf", 700, false),
		face("Italic.ttf", 400, true),
		face("BoldItalic.ttf", 700, true),
	})

	if filenameOf(slots.Regular) != "Regular.ttf" {
		t.Errorf("Regular = %s, want Regular.ttf", filenameOf(slots.Regular))
	}
	if filenameOf(slots.Bold) != "Bold.ttf" {
		t.Errorf("Bold = %s, want Bold.ttf", filenameOf(slots.Bold))
	}
	if filenameOf(slots.Italic) != "Italic.ttf" {
		t.Errorf("Italic = %s, want Italic.ttf", filenameOf(slots.Italic))
	}
	if filenameOf(slots.BoldItalic) != "BoldItalic.ttf" {
		t.Errorf("BoldItalic = %s, want BoldItalic.ttf", filenameOf(slots.BoldItalic))
	}
	if len(slots.Unmatched) != 0 {
		t.Errorf("Unmatched = %v, want none", slots.Unmatched)
	}
}

func TestAssignSlots_RegularOnly(t *testing.T) {
	slots := assignSlots([]fontFile{face("Regular.ttf", 400, false)})

	if filenameOf(slots.Regular) != "Regular.ttf" {
		t.Errorf("Regular = %s, want Regular.ttf", filenameOf(slots.Regular))
	}
	if slots.Bold != nil || slots.Italic != nil || slots.BoldItalic != nil {
		t.Error("expected Bold/Italic/BoldItalic to stay nil for a single-face upload")
	}
}

func TestAssignSlots_NoRegularUsesClosestWeight(t *testing.T) {
	// Only a Medium (500) file: intermediate weights map to the closest
	// slot, so a lone 500 should still become Regular rather than
	// leaving the family unregisterable.
	slots := assignSlots([]fontFile{face("Medium.ttf", 500, false)})

	if filenameOf(slots.Regular) != "Medium.ttf" {
		t.Errorf("Regular = %s, want Medium.ttf (closest to 400)", filenameOf(slots.Regular))
	}
}

func TestAssignSlots_GoogleFontsStaticDump(t *testing.T) {
	// A full Google Fonts static/ folder for one family: 9 weights,
	// non-italic. Only the exact 400/700 files should be used.
	var files []fontFile
	for _, w := range []int{100, 200, 300, 400, 500, 600, 700, 800, 900} {
		files = append(files, face(weightFilename(w), w, false))
	}
	slots := assignSlots(files)

	if filenameOf(slots.Regular) != "w400.ttf" {
		t.Errorf("Regular = %s, want w400.ttf", filenameOf(slots.Regular))
	}
	if filenameOf(slots.Bold) != "w700.ttf" {
		t.Errorf("Bold = %s, want w700.ttf", filenameOf(slots.Bold))
	}
	wantUnmatched := []string{"w100.ttf", "w200.ttf", "w300.ttf", "w500.ttf", "w600.ttf", "w800.ttf", "w900.ttf"}
	sort.Strings(wantUnmatched)
	if !equalStrings(slots.Unmatched, wantUnmatched) {
		t.Errorf("Unmatched = %v, want %v", slots.Unmatched, wantUnmatched)
	}
}

func weightFilename(w int) string {
	names := map[int]string{
		100: "w100.ttf", 200: "w200.ttf", 300: "w300.ttf", 400: "w400.ttf", 500: "w500.ttf",
		600: "w600.ttf", 700: "w700.ttf", 800: "w800.ttf", 900: "w900.ttf",
	}
	return names[w]
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestAssignSlots_VariableFontFillsRegularAndItalic(t *testing.T) {
	slots := assignSlots([]fontFile{
		variableFace("Inter-VariableFont_wght.ttf", false, 100, 900),
		variableFace("Inter-Italic-VariableFont_wght.ttf", true, 100, 900),
	})

	if filenameOf(slots.Regular) != "Inter-VariableFont_wght.ttf" {
		t.Errorf("Regular = %s, want the variable font", filenameOf(slots.Regular))
	}
	if slots.RegularWeightRange != "100 900" {
		t.Errorf("RegularWeightRange = %q, want %q", slots.RegularWeightRange, "100 900")
	}
	if filenameOf(slots.Italic) != "Inter-Italic-VariableFont_wght.ttf" {
		t.Errorf("Italic = %s, want the italic variable font", filenameOf(slots.Italic))
	}
	if slots.ItalicWeightRange != "100 900" {
		t.Errorf("ItalicWeightRange = %q, want %q", slots.ItalicWeightRange, "100 900")
	}
	if slots.Bold != nil || slots.BoldItalic != nil {
		t.Error("a variable font must never fill Bold/BoldItalic")
	}
}

func TestAssignSlots_StaticRegularPreferredOverVariable(t *testing.T) {
	slots := assignSlots([]fontFile{
		face("Regular.ttf", 400, false),
		variableFace("Variable.ttf", false, 100, 900),
	})

	if filenameOf(slots.Regular) != "Regular.ttf" {
		t.Errorf("Regular = %s, want the static file to win", filenameOf(slots.Regular))
	}
	if slots.RegularWeightRange != "" {
		t.Errorf("RegularWeightRange = %q, want empty (static face, not variable)", slots.RegularWeightRange)
	}
	if len(slots.Unmatched) != 1 || slots.Unmatched[0] != "Variable.ttf" {
		t.Errorf("Unmatched = %v, want [Variable.ttf]", slots.Unmatched)
	}
}

func TestAssignSlots_NoFamilyMatchLeavesRegularNil(t *testing.T) {
	// Only Bold and Italic uploaded, no Regular candidate at all.
	slots := assignSlots([]fontFile{
		face("Bold.ttf", 700, false),
		face("Italic.ttf", 400, true),
	})

	if slots.Regular != nil {
		t.Errorf("Regular = %s, want nil", filenameOf(slots.Regular))
	}
}

func TestGroupByFamily(t *testing.T) {
	files := []fontFile{
		{Filename: "a.ttf", Meta: FontMetadata{Family: "Inter"}},
		{Filename: "b.ttf", Meta: FontMetadata{Family: "Roboto"}},
		{Filename: "c.ttf", Meta: FontMetadata{Family: "Inter"}},
		{Filename: "d.ttf", Meta: FontMetadata{Family: "  "}}, // blank after trim, dropped
	}
	groups := groupByFamily(files)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if len(groups["Inter"]) != 2 {
		t.Errorf("Inter group = %d files, want 2", len(groups["Inter"]))
	}
	if len(groups["Roboto"]) != 1 {
		t.Errorf("Roboto group = %d files, want 1", len(groups["Roboto"]))
	}
}

func TestGuessFontMetadataFromFilename(t *testing.T) {
	tests := []struct {
		filename   string
		wantFamily string
		wantWeight int
		wantItalic bool
	}{
		{"Roboto-Bold.ttf", "Roboto", 700, false},
		{"Roboto-Regular.ttf", "Roboto", 400, false},
		{"OpenSans-Italic.woff2", "OpenSans", 400, true},
		{"MyFont-BoldItalic.ttf", "MyFont", 700, true},
	}
	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			meta := guessFontMetadataFromFilename(tt.filename)
			if meta.Family != tt.wantFamily {
				t.Errorf("Family = %q, want %q", meta.Family, tt.wantFamily)
			}
			if meta.Weight != tt.wantWeight {
				t.Errorf("Weight = %d, want %d", meta.Weight, tt.wantWeight)
			}
			if meta.Italic != tt.wantItalic {
				t.Errorf("Italic = %v, want %v", meta.Italic, tt.wantItalic)
			}
		})
	}
}

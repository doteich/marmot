package main

import (
	"os"
	"strings"
	"testing"
)

func TestSanitizeSVG(t *testing.T) {
	// 1. Test stripping of <?xml>, <!DOCTYPE>, and dangerous <script>
	malicious := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">
<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" onload="alert('xss')">
  <script>alert('bad');</script>
  <rect x="0" y="0" width="100" height="50" fill="red" onclick="runCode()" />
</svg>`)

	clean, err := SanitizeSVG(malicious)
	if err != nil {
		t.Fatalf("SanitizeSVG failed: %v", err)
	}

	cleanStr := string(clean)

	if strings.Contains(cleanStr, "<?xml") {
		t.Errorf("Sanitized SVG should not contain <?xml")
	}
	if strings.Contains(cleanStr, "<!DOCTYPE") {
		t.Errorf("Sanitized SVG should not contain <!DOCTYPE")
	}
	if strings.Contains(cleanStr, "<script") {
		t.Errorf("Sanitized SVG should not contain <script>")
	}
	if strings.Contains(cleanStr, "onload") {
		t.Errorf("Sanitized SVG should not contain onload")
	}
	if strings.Contains(cleanStr, "onclick") {
		t.Errorf("Sanitized SVG should not contain onclick")
	}
	if !strings.Contains(cleanStr, "viewBox=\"0 0 200 100\"") {
		t.Errorf("Sanitized SVG should synthesize viewBox: got %s", cleanStr)
	}

	// 2. Test with sample.svg from the workspace root
	sampleData, err := os.ReadFile("../sample.svg")
	if err == nil {
		sampleClean, err := SanitizeSVG(sampleData)
		if err != nil {
			t.Fatalf("Failed to sanitize sample.svg: %v", err)
		}
		sampleCleanStr := string(sampleClean)
		if strings.Contains(sampleCleanStr, "content=") {
			t.Errorf("Sanitized sample.svg should not contain draw.io content attribute")
		}
		if !strings.Contains(sampleCleanStr, "data-cell-id=\"wYcdrV7rxjeMivQmTptT-7\"") {
			t.Errorf("Sanitized sample.svg should preserve data-cell-id attributes")
		}
	}
}

// Hand-authored and AI-generated SVGs usually carry no ids at all, which made
// every shape unselectable in the designer's element picker.
func TestSanitizeSVGAssignsStableIds(t *testing.T) {
	input := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 50" width="100%" height="100%">
  <defs>
    <linearGradient id="steel" x1="0%" y1="0%" x2="100%" y2="0%">
      <stop offset="0%" stop-color="#c4c9ce" />
    </linearGradient>
  </defs>
  <g stroke="#333">
    <rect x="0" y="0" width="10" height="10" fill="url(#steel)" />
    <rect x="20" y="0" width="10" height="10" />
  </g>
  <path d="M 0 0 L 10 10" />
  <circle cx="5" cy="5" r="2" />
  <line x1="0" y1="0" x2="5" y2="5" />
  <text x="1" y="1">label</text>
</svg>`)

	clean, err := SanitizeSVG(input)
	if err != nil {
		t.Fatalf("SanitizeSVG failed: %v", err)
	}
	cleanStr := string(clean)

	// Every bindable shape becomes targetable, in document order.
	for _, want := range []string{
		`id="marmot-g-1"`,
		`id="marmot-rect-2"`,
		`id="marmot-rect-3"`,
		`id="marmot-path-4"`,
		`id="marmot-circle-5"`,
	} {
		if !strings.Contains(cleanStr, want) {
			t.Errorf("expected synthesized %s in:\n%s", want, cleanStr)
		}
	}

	// Elements the picker cannot bind must be left untouched.
	for _, unwanted := range []string{"marmot-line-", "marmot-text-", "marmot-stop-", "marmot-defs-"} {
		if strings.Contains(cleanStr, unwanted) {
			t.Errorf("did not expect a synthesized id for %q in:\n%s", unwanted, cleanStr)
		}
	}

	// Author-provided ids are never replaced.
	if !strings.Contains(cleanStr, `id="steel"`) {
		t.Errorf("existing id on <linearGradient> must be preserved:\n%s", cleanStr)
	}

	// Re-sanitizing must not mint additional ids, so bindings survive a re-upload.
	again, err := SanitizeSVG(clean)
	if err != nil {
		t.Fatalf("second SanitizeSVG failed: %v", err)
	}
	if got, want := strings.Count(string(again), "marmot-"), strings.Count(cleanStr, "marmot-"); got != want {
		t.Errorf("re-sanitizing changed the number of synthesized ids: %d -> %d", want, got)
	}
}

func TestSanitizeSVGAvoidsIdCollisions(t *testing.T) {
	// The document already occupies a name the generator would produce.
	input := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
  <rect id="marmot-rect-1" x="0" y="0" width="1" height="1" />
  <rect x="2" y="0" width="1" height="1" />
</svg>`)

	clean, err := SanitizeSVG(input)
	if err != nil {
		t.Fatalf("SanitizeSVG failed: %v", err)
	}
	cleanStr := string(clean)

	if !strings.Contains(cleanStr, `id="marmot-rect-1"`) {
		t.Errorf("pre-existing id must be preserved:\n%s", cleanStr)
	}
	if !strings.Contains(cleanStr, `id="marmot-rect-2"`) {
		t.Errorf("generated id must skip the already-used name:\n%s", cleanStr)
	}
	if n := strings.Count(cleanStr, `id="marmot-rect-1"`); n != 1 {
		t.Errorf("id marmot-rect-1 appears %d times, want 1", n)
	}
}

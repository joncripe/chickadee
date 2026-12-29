package site

import (
	"io/fs"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mostlybirds/chickadee/internal/collectors"
)

const (
	textContrast       = 4.5
	chartContrast      = 3
	decorationContrast = 2
	// See https://www.w3.org/WAI/WCAG22/Understanding/use-of-color
	neighborContrast = 1.5
)

var (
	seasonBlock = regexp.MustCompile(`:root\[data-season="(\w+)"\] \{([^}]*)\}`)
	sharedBlock = regexp.MustCompile(`:root \{([^}]*)\}`)
	seasonColor = regexp.MustCompile(`--(\w+): light-dark\(#([0-9a-f]{6}), #([0-9a-f]{6})\);`)
	anyColor    = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b[^-\w]|\b(rgb|hsl|oklch)a?\(`)
	inlineCode  = regexp.MustCompile(`(?i)<style|\sstyle=|\son\w+=|<script>`)
	retrograde  = regexp.MustCompile(`\["(\d{4}-\d\d-\d\d)", "(\d{4}-\d\d-\d\d)"\]`)
	otherSite   = regexp.MustCompile(`(?i)<(link|script|img)\s[^>]*(src|href)="(https?:)?//`)
)

func readPage(t *testing.T) map[string]string {
	t.Helper()
	page := map[string]string{}
	err := fs.WalkDir(assets, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(assets, path)
		page[entry.Name()] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func TestPageNamesNoCollector(t *testing.T) {
	for name, content := range readPage(t) {
		for _, collector := range collectors.All {
			if strings.Contains(content, collector.ID) {
				t.Errorf("%s contains %q, but the page must work for any collector", name, collector.ID)
			}
		}
	}
}

func TestPageLoadsOnlyItsOwnFiles(t *testing.T) {
	index := readPage(t)["index.html"]
	if !strings.Contains(index, `http-equiv="Content-Security-Policy" content="default-src 'self'"`) {
		t.Error("index.html doesn't block inline code and other sites")
	}
	for _, pattern := range []*regexp.Regexp{inlineCode, otherSite} {
		if found := pattern.FindString(index); found != "" {
			t.Errorf("index.html contains %q", found)
		}
	}
}

func TestRetrogradesAreInOrder(t *testing.T) {
	const day = 24 * time.Hour
	dates := retrograde.FindAllStringSubmatch(readPage(t)["season.js"], -1)
	if len(dates) == 0 {
		t.Fatal("season.js has no retrogrades")
	}

	var previous time.Time
	for _, pair := range dates {
		start, err := time.Parse(time.DateOnly, pair[1])
		if err != nil {
			t.Fatal(err)
		}
		end, err := time.Parse(time.DateOnly, pair[2])
		if err != nil {
			t.Fatal(err)
		}
		if length := end.Sub(start); length < 19*day || length > 25*day {
			t.Errorf("%s to %s is %v long, want about three weeks", pair[1], pair[2], length)
		}
		if gap := start.Sub(previous); !previous.IsZero() && (gap < 80*day || gap > 105*day) {
			t.Errorf("%s starts %v after the one before it, want about three months", pair[1], gap)
		}
		previous = end
	}
}

func TestSeasonsAreReadable(t *testing.T) {
	page := readPage(t)
	for _, name := range []string{"birds.css", "page.css", "planets.css", "wanderer.css"} {
		if found := anyColor.FindString(page[name]); found != "" {
			t.Errorf("%s contains the color %q, but colors belong in seasons.css", name, found)
		}
	}

	pairs := []struct {
		front, back string
		want        float64
	}{
		{"text", "page", textContrast},
		{"text", "surface", textContrast},
		{"muted", "page", textContrast},
		{"muted", "surface", textContrast},
		{"link", "page", textContrast},
		{"link", "surface", textContrast},
		{"surface", "good", textContrast},
		{"surface", "bad", textContrast},
		{"cheek", "alert", textContrast},
		{"deep", "ice", textContrast},
		{"gold", "back", decorationContrast},
		{"main", "surface", chartContrast},
		{"rest", "surface", chartContrast},
		{"main", "rest", neighborContrast},
		{"odd", "surface", chartContrast},
		{"odd", "main", neighborContrast},
	}

	shared := ""
	if block := sharedBlock.FindStringSubmatch(page["seasons.css"]); block != nil {
		shared = block[1]
	}

	seasons := map[string]bool{}
	for _, block := range seasonBlock.FindAllStringSubmatch(page["seasons.css"], -1) {
		season := block[1]
		seasons[season] = true
		light, dark := map[string]string{}, map[string]string{}
		for _, color := range seasonColor.FindAllStringSubmatch(shared+block[2], -1) {
			light[color[1]], dark[color[1]] = color[2], color[3]
		}

		for mode, colors := range map[string]map[string]string{"light": light, "dark": dark} {
			glow := colors["glow"]
			for _, name := range []string{"text", "muted", "link"} {
				if glow != "" && contrast(t, colors[name], glow) < textContrast {
					t.Errorf("%s %s: --%s isn't readable on --glow", season, mode, name)
				}
			}
			for _, pair := range pairs {
				front, back := colors[pair.front], colors[pair.back]
				if front == "" || back == "" {
					t.Errorf("%s %s has no --%s or --%s", season, mode, pair.front, pair.back)
					continue
				}
				if got := contrast(t, front, back); got < pair.want {
					t.Errorf("%s %s: --%s on --%s has contrast %.2f, want %.1f", season, mode, pair.front, pair.back, got, pair.want)
				}
			}
		}
	}

	got := slices.Sorted(maps.Keys(seasons))
	if want := []string{"autumn", "spring", "summer", "winter"}; !slices.Equal(got, want) {
		t.Errorf("seasons = %v, want %v", got, want)
	}
}

// See https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum
func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	lighter, darker := luminance(t, a), luminance(t, b)
	if lighter < darker {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05)
}

func luminance(t *testing.T, color string) float64 {
	t.Helper()
	total := 0.0
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		channel, err := strconv.ParseUint(color[2*i:2*i+2], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		value := float64(channel) / 255
		if value <= 0.04045 {
			value /= 12.92
		} else {
			value = math.Pow((value+0.055)/1.055, 2.4)
		}
		total += weight * value
	}
	return total
}

func TestContrast(t *testing.T) {
	if got := contrast(t, "000000", "ffffff"); math.Abs(got-21) > 0.001 {
		t.Errorf("black on white = %.2f, want 21", got)
	}
	if got := contrast(t, "ffffff", "777777"); math.Abs(got-4.48) > 0.005 {
		t.Errorf("white on gray = %.2f, want 4.48", got)
	}
}

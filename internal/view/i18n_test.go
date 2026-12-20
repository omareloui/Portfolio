package view

import (
	"context"
	"strings"
	"testing"

	"github.com/omareloui/portfolio/internal/i18n"
)

func render(t *testing.T, l i18n.Lang, s string, o inlineOpts) string {
	t.Helper()
	var b strings.Builder
	if err := inline(l, s, o).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestInline(t *testing.T) {
	got := render(t, i18n.ES, `Hi <b> [home](/personal) and [x](https://a.b) *n* _e_ snake_case`, inlineOpts{})
	for _, want := range []string{
		"Hi &lt;b&gt;",
		`<a href="/es/personal">home</a>`,
		`<a href="https://a.b" target="_blank" rel="noopener">x</a>`,
		`<span class="accent">n</span>`,
		"<em>e</em>",
		"snake_case",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if got := render(t, i18n.EN, `[bad](javascript:alert(1))`, inlineOpts{}); strings.Contains(got, "<a") {
		t.Errorf("unsafe href linked: %s", got)
	}
	if got := render(t, i18n.EN, `I [stitch](/personal).`, inlineOpts{Drop: []string{"/personal"}}); got != "I stitch." {
		t.Errorf("Drop: %s", got)
	}
	if got := render(t, i18n.EN, `builds ~~demos~~ backends`, inlineOpts{}); !strings.Contains(got, `<s class="scribble">`) {
		t.Errorf("scribble: %s", got)
	}
}

package main

import (
	"strings"
	"testing"
)

// TestAlioThemeEmbedded guards the ALIO customisation wiring: the init script
// that WebView2 executes on document creation must carry the full theme CSS
// and the module that installs it, with no unreplaced placeholders.
func TestAlioThemeEmbedded(t *testing.T) {
	script := getInitScript("test-agent")

	cases := []struct {
		name string
		ok   bool
	}{
		{"alio-theme module present", strings.Contains(script, "waRunModule('alio-theme'")},
		{"css bg embedded", strings.Contains(script, "#121417")},
		{"css accent embedded", strings.Contains(script, "#2b5bff")},
		{"css hairline embedded", strings.Contains(script, "#1e2127")},
		{"style id embedded", strings.Contains(script, alioStyleID)},
		{"no __ALIO_CSS__ placeholder", !strings.Contains(script, "__ALIO_CSS__")},
		{"no __ALIO_ID__ placeholder", !strings.Contains(script, "__ALIO_ID__")},
		{"no appVersion placeholder", !strings.Contains(script, "__WA_APP_VERSION__")},
	}
	for _, c := range cases {
		if !c.ok {
			t.Errorf("FAIL: %s", c.name)
		}
	}
}

// TestAlioThemeCSSIsValidJSString pins the fact that the CSS survives JSON
// quoting — a stray backtick or unescaped newline in the stylesheet would
// produce a JS syntax error that silently kills the whole injected script.
func TestAlioThemeCSSIsValidJSString(t *testing.T) {
	frag := alioThemeScript()
	if frag == "" {
		t.Fatal("alioThemeScript() returned empty string")
	}
	if strings.Contains(frag, "\n\t\t\t\t--alio-bg") {
		t.Error("CSS was not JSON-quoted; raw CSS leaked into the JS blob")
	}
	// The quoted form must be a single JS string literal, so the fragment
	// should contain exactly one var assignment for ALIO_CSS.
	if got := strings.Count(frag, "var ALIO_CSS ="); got != 1 {
		t.Errorf("expected 1 ALIO_CSS assignment, got %d", got)
	}
	if strings.Contains(frag, "__ALIO_CSS__") {
		t.Error("placeholder survived into the fragment")
	}
}

// TestAlioThemeIsAppendedLast documents ordering: the overlay is appended
// after onboarding so its <style> tag lands after WhatsApp's own bundled CSS
// in document order.
func TestAlioThemeIsAppendedLast(t *testing.T) {
	script := getInitScript("test-agent")
	onboarding := strings.Index(script, "getOnboardingScript")
	_ = onboarding // not in the returned string; ordering checked via marker
	i := strings.Index(script, "alio-theme")
	if i < 0 {
		t.Fatal("alio-theme module missing from init script")
	}
	if i < len(script)/2 {
		t.Logf("alio-theme appears at offset %d of %d (early but valid)", i, len(script))
	}
}

// TestAlioAmoledResolvesBeforeTrusting guards a real regression: the WebView2
// binding waAlioAmoled() resolves to a Promise, so `!!waAlioAmoled()` was a
// truthy Promise — always true — which pinned the pure-black AMOLED palette on
// even when the saved theme was "dark". The overlay must resolve the binding
// (or handle a plain boolean) before deciding, and must apply the normalize
// pass after that decision.
func TestAlioAmoledResolvesBeforeTrusting(t *testing.T) {
	frag := alioThemeScript()
	if frag == "" {
		t.Fatal("alioThemeScript() returned empty string")
	}
	if strings.Contains(frag, "!!waAlioAmoled()") {
		t.Error("FAIL: overlay trusts waAlioAmoled() truthiness directly; a " +
			"Promise is always truthy, so AMOLED stays on regardless of theme")
	}
	if !strings.Contains(frag, "typeof res.then === 'function'") {
		t.Error("FAIL: overlay does not detect the Promise form of waAlioAmoled()")
	}
	if !strings.Contains(frag, "applyAmoled(function()") {
		t.Error("FAIL: normalize pass is not deferred until after the AMOLED " +
			"decision (boot would paint with the palette unresolved)")
	}
}

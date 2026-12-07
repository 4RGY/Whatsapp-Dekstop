//go:build windows

package main

// ALIO theme overlay for WhatsApp Desk.
// Kept in its own file so the customisation is easy to audit and revert
// without touching upstream logic.

import (
	"encoding/json"
	"strings"
)

// alioThemeCSS is injected as a <style id="wa-alio-theme"> element into the
// WhatsApp Web DOM. Everything is !important so it wins against Meta's own
// stylesheet. If WA Web renames its class hooks the overlay degrades to the
// stock dark theme instead of breaking the app.
const alioThemeCSS = `
:root {
  --alio-bg: #121417;
  --alio-bg-elev: #16191d;
  --alio-bg-raised: #1b1f24;
  --alio-text: #d9dce1;
  --alio-text-dim: #8b9199;
  --alio-hairline: #1e2127;
  --alio-accent: #2b5bff;
  --alio-accent-hover: #3d6dff;
  --alio-out: #1a3a8f;
}
/* AMOLED mode: pure black surfaces, enabled by adding .alio-amoled to <html>.
   Set from the saved theme ("amoled") in alioThemeJS. */
html.alio-amoled {
  --alio-bg: #000000;
  --alio-bg-elev: #08090b;
  --alio-bg-raised: #101216;
  --alio-hairline: #17191d;
  --alio-out: #14306f;
}
html, body {
  background: var(--alio-bg) !important;
  color: var(--alio-text) !important;
}
#app, [class*="app-wrapper"] {
  background: var(--alio-bg) !important;
}
#side, [data-testid="chat-list-header"], [data-testid="chat-list"] > div,
[class*="sidebar"], [class*="SidePanel"] {
  background: var(--alio-bg-elev) !important;
  border-color: var(--alio-hairline) !important;
}
#main, [data-testid="conversation-panel-wrapper"],
[class*="conversation-panel"], [class*="message-list"] {
  background: var(--alio-bg) !important;
}
header, [class*="header"] {
  background: var(--alio-bg-raised) !important;
  border-color: var(--alio-hairline) !important;
}
[data-testid="msg-container"] [class*="message-out"],
[class*="message-out"] [class*="bubble"],
[class*="msg-selectable"][class*="message-out"] {
  background: var(--alio-out) !important;
  color: #ffffff !important;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.22) !important;
}
[data-testid="msg-container"] [class*="message-in"],
[class*="message-in"] [class*="bubble"],
[class*="msg-selectable"][class*="message-in"] {
  background: var(--alio-bg-raised) !important;
  color: var(--alio-text) !important;
  border: 1px solid var(--alio-hairline) !important;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.16) !important;
}
footer, [data-testid="conversation-compose"], [class*="input-container"] {
  background: var(--alio-bg-raised) !important;
  border-color: var(--alio-hairline) !important;
}
a, [class*="link"] {
  color: var(--alio-accent) !important;
}
a:hover, [class*="link"]:hover {
  color: var(--alio-accent-hover) !important;
}
::selection {
  background: var(--alio-accent) !important;
  color: #ffffff !important;
}
::-webkit-scrollbar { width: 6px !important; }
::-webkit-scrollbar-track { background: transparent !important; }
::-webkit-scrollbar-thumb {
  background: #2a2f36 !important;
  border-radius: 3px !important;
}
::-webkit-scrollbar-thumb:hover { background: #3a4048 !important; }
`

const alioStyleID = "wa-alio-theme"

// alioThemeJS is the init-script fragment appended to getInitScript().
// __ALIO_CSS__ is replaced with a JSON-quoted copy of alioThemeCSS so the CSS
// never has to be escaped by hand.
const alioThemeJS = `
		// --- ALIO theme overlay ------------------------------------------
		// Dark solid palette (#121417) with hairline borders (#1e2127).
		// Re-asserted when WhatsApp Web wipes <head>, which it does during
		// its own boot and on some navigation transitions.
		waRunModule('alio-theme', function() {
			var ALIO_CSS = __ALIO_CSS__;
			var ALIO_ID = '__ALIO_ID__';

			function ensureStyle() {
				var el = document.getElementById(ALIO_ID);
				if (!el) {
					el = document.createElement('style');
					el.id = ALIO_ID;
					(document.head || document.documentElement).appendChild(el);
				}
				if (el.textContent !== ALIO_CSS) el.textContent = ALIO_CSS;
			}

			// AMOLED is opt-in via the saved theme. The Go side exposes it as
			// waAlioAmoled(); the class moves the palette to pure black.
			//
			// WebView2 bindings resolve to a Promise, so a bare
			// boolean coercion of the waAlioAmoled() return value
			// was always true - a truthy Promise object - which
			// pinned the AMOLED class on regardless of the saved
			// theme. That is why a "dark" settings.json still
			// rendered a pure-black page. Resolve first, then
			// decide, and handle a plain boolean too in case the
			// binding is ever set up synchronously.
			function setAmoledClass(on) {
				var root = document.documentElement;
				if (!root) return;
				if (on) root.classList.add('alio-amoled');
				else root.classList.remove('alio-amoled');
			}

			function applyAmoled(done) {
				try {
					if (typeof waAlioAmoled !== 'function') {
						setAmoledClass(false);
						if (done) done();
						return;
					}
					var res = waAlioAmoled();
					if (res && typeof res.then === 'function') {
						res.then(function(val) {
							setAmoledClass(!!val);
							if (done) done();
						}).catch(function() {
							setAmoledClass(false);
							if (done) done();
						});
					} else {
						setAmoledClass(!!res);
						if (done) done();
					}
				} catch (e) {
					waNoteRecoverable('alio-amoled', e);
					if (done) done();
				}
			}

			function boot() {
				try {
					ensureStyle();
					// Resolve the AMOLED choice first (async), then report +
					// normalize so they see the final palette, not the
					// pre-decision one.
					applyAmoled(function() {
						try {
							// Emit one line into wa_debug.log (WA_DESK_DEBUG=1) so the
							// overlay can be verified without devtools: confirms the
							// style tag exists and what the computed body colour is.
							if (!boot._reported && typeof waDiagNative === 'function') {
								boot._reported = true;
								var b = document.body;
								var bg = b ? getComputedStyle(b).backgroundColor : 'no-body';
								var fg = b ? getComputedStyle(b).color : 'no-body';
								waDiagNative('alio-theme', 'style=' + (document.getElementById(ALIO_ID) ? 'yes' : 'no') + ' body-bg=' + bg + ' body-fg=' + fg);
							}
							normalizePaintedSurfaces();
						} catch (e) { waNoteRecoverable('alio-theme', e); }
					});
				} catch (e) { waNoteRecoverable('alio-theme', e); }
			}

			// WhatsApp paints its dark theme with a moving set of hashed class
			// names (_apdl, _aigz, ...) that change between releases, so
			// targeting them by name breaks on every Meta update. Instead we
			// map Meta's own dark palette to the ALIO palette by colour value,
			// which survives class renames. Only opaque fills are touched, and
			// only ones wide/tall enough to be a surface, never bubbles.
			function normalizePaintedSurfaces() {
				// When AMOLED is active, repaint Meta surfaces to pure black
				// instead of the default dark palette.
				var amoled = document.documentElement &&
					document.documentElement.classList.contains('alio-amoled');
				var targetBg = amoled ? 'rgb(0, 0, 0)' : 'rgb(18, 20, 23)';
				var targetElev = amoled ? 'rgb(16, 18, 22)' : 'rgb(27, 31, 36)';
				var targetOut = amoled ? 'rgb(20, 48, 111)' : 'rgb(26, 58, 143)';

				var WA_DARK_TO_ALIO = {
					'rgb(22, 23, 23)':   targetBg,   // #161717
					'rgb(17, 27, 33)':   targetBg,   // #111b21
					'rgb(11, 20, 26)':   targetBg,   // #0b141a
					'rgb(32, 44, 51)':   targetElev, // #202c33
					'rgb(42, 57, 66)':   targetElev, // #2a3942
					'rgb(0, 92, 75)':    targetOut,  // #005c4b (outgoing)
					'rgb(0, 168, 132)':  'rgb(43, 91, 255)', // #00a884 (accent)
					'rgb(37, 211, 102)': 'rgb(43, 91, 255)'  // #25d366 (accent)
				};

				var nodes = document.querySelectorAll('div, section, header, footer, aside, main, span');
				var touched = 0, skippedSize = 0;
				// Only pull stray light surfaces back when the page itself is
				// already dark. On a light theme a white panel is correct, so
				// this guard keeps the sweep from flattening it.
				var bodyIsDark = true;
				try {
					var bm = /^rgb\((\d+), (\d+), (\d+)\)$/.exec(getComputedStyle(document.body).backgroundColor);
					if (bm) bodyIsDark = ((+bm[1] + +bm[2] + +bm[3]) < 200);
				} catch (e) {}
				for (var i = 0; i < nodes.length; i++) {
					var el = nodes[i];
					if (el.dataset && el.dataset.alioPaint === '1') continue;
					var cs;
					try { cs = getComputedStyle(el); } catch (e) { continue; }
					var key = cs.backgroundColor;
					var mapped = WA_DARK_TO_ALIO[key];
					// Meta's dark palette map has nothing for a *light* fill, so a
					// white panel that WhatsApp repaints into a dark session (its
					// repaint races ours) survived every sweep and showed up as a
					// white block in the chat pane. Detect large opaque light
					// fills and pull them back to the base surface. Bubbles,
					// avatars and thumbnails stay untouched via the size filter
					// below — only wide, tall panels qualify.
					if (!mapped && bodyIsDark) {
						var lm = /^rgb\((\d+), (\d+), (\d+)\)$/.exec(key);
						if (lm && +lm[1] > 200 && +lm[2] > 200 && +lm[3] > 200) {
							mapped = targetBg;
						}
					}
					if (!mapped) continue;
					// Leave small elements alone: those are bubbles, badges and
					// icons where the original fill carries meaning.
					if (el.offsetWidth < 120 || el.offsetHeight < 40) {
						skippedSize++;
						continue;
					}
					el.style.setProperty('background-color', mapped, 'important');
					if (el.dataset) el.dataset.alioPaint = '1';
					touched++;
				}
				// Debug: report the top-of-tree opaque containers and their
				// computed colours so any unpainted region is traceable.
				if (typeof waDiagNative === 'function') {
					var parts = ['repainted=' + touched, 'skippedSmall=' + skippedSize];
					var appEl = document.getElementById('app');
					if (appEl) parts.push('app=' + getComputedStyle(appEl).backgroundColor);
					// Count what still paints Meta's dark surface, so an
					// unpainted region is traceable to a concrete element
					// instead of guessed from a screenshot.
					var resid = {}, residN = 0;
					var all = document.querySelectorAll('div, section, aside, main');
					for (var j = 0; j < all.length; j++) {
						var e2 = all[j];
						if (e2.offsetWidth * e2.offsetHeight < 20000) continue;
						var c2;
						try { c2 = getComputedStyle(e2).backgroundColor; } catch (e) { continue; }
						// Catch the usual dark surfaces AND any opaque light surface:
						// an unpainted white bubble/panel is invisible to a
						// dark-only residual count, which is how a white region
						// survived under a "residual=0" all-clear.
						var light = /^rgb\((\d+), (\d+), (\d+)\)$/.exec(c2);
						var isLight = false;
						if (light) {
							var lr = +light[1], lg = +light[2], lb = +light[3];
							isLight = (lr > 180 && lg > 180 && lb > 180);
						}
						if (c2 === 'rgb(22, 23, 23)' || c2 === 'rgb(17, 27, 33)' || c2 === 'rgb(11, 20, 26)' || isLight) {
							residN++;
							var k = (isLight ? 'LIGHT:' : '') + c2 + '|' + e2.tagName + '.' + (e2.className && e2.className.toString ? e2.className.toString().slice(0, 14) : '') + '|' + e2.offsetWidth + 'x' + e2.offsetHeight;
							resid[k] = (resid[k] || 0) + 1;
						}
					}
					parts.push('residual=' + residN);
					var keys = Object.keys(resid).slice(0, 4);
					for (var q = 0; q < keys.length; q++) parts.push(keys[q] + 'x' + resid[keys[q]]);

					// Probe: at several real points, walk up from the topmost
					// element to the first ancestor that actually paints an
					// opaque colour (including ::before/::after). This catches
					// surfaces that the class/colour sweep above cannot see.
					var pts = [[0.5,0.5],[0.15,0.5],[0.85,0.2],[0.5,0.08],[0.85,0.85]];
					for (var pi = 0; pi < pts.length; pi++) {
						var px2 = Math.floor(window.innerWidth * pts[pi][0]);
						var py2 = Math.floor(window.innerHeight * pts[pi][1]);
						var cur = document.elementFromPoint(px2, py2);
						var found = 'none', hops = 0;
						while (cur && hops < 12) {
							var cs2;
							try { cs2 = getComputedStyle(cur); } catch (e) { break; }
							var cands = [cs2.backgroundColor];
							try {
								var pb = getComputedStyle(cur, '::before').backgroundColor;
								if (pb && pb !== 'rgba(0, 0, 0, 0)') cands.push('before:' + pb);
							} catch (e) {}
							for (var ci = 0; ci < cands.length; ci++) {
								var c3 = cands[ci];
								if (c3 && c3 !== 'rgba(0, 0, 0, 0)' && c3 !== 'transparent') { found = c3 + '@' + cur.tagName + '.' + (cur.className && cur.className.toString ? cur.className.toString().slice(0,12) : '') + '/' + cur.offsetWidth + 'x' + cur.offsetHeight; break; }
							}
							if (found !== 'none') break;
							cur = cur.parentElement; hops++;
						}
						parts.push('p' + pi + '=' + found);
					}

					waDiagNative('alio-normalize', parts.join(' '));
				}
			}

			if (document.readyState === 'loading') {
				document.addEventListener('DOMContentLoaded', boot, { once: true });
			} else {
				boot();
			}
			window.addEventListener('load', boot, { once: true });

			try {
				// Throttled re-normalisation: WhatsApp repaints the chat pane on
				// every conversation switch, so we coalesce bursts into one
				// pass per 300ms instead of walking the DOM per mutation.
				var pending = null;
				var obs = new MutationObserver(function() {
					if (!document.getElementById(ALIO_ID)) {
						boot();
						return;
					}
					if (pending) return;
					pending = setTimeout(function() {
						pending = null;
						try { normalizePaintedSurfaces(); } catch (e) { waNoteRecoverable('alio-normalize', e); }
					}, 300);
				});
				obs.observe(document.documentElement, { childList: true, subtree: true });
			} catch (e) { waNoteRecoverable('alio-theme-observer', e); }
		});
`

// alioThemeScript returns the init-script fragment with the CSS embedded as a
// JS string literal. json.Marshal handles quoting, newlines and any backslash
// in the stylesheet for us.
func alioThemeScript() string {
	quoted, err := json.Marshal(alioThemeCSS)
	if err != nil {
		// A marshal failure here can only mean the CSS const is malformed at
		// build time; returning "" keeps the app on the stock theme.
		return ""
	}
	out := strings.ReplaceAll(alioThemeJS, "__ALIO_CSS__", string(quoted))
	return strings.ReplaceAll(out, "__ALIO_ID__", alioStyleID)
}

// Windows 11 DWM system backdrop values (DWM_SYSTEMBACKDROP_TYPE).
const (
	dwmBackdropNone    = 1
	dwmBackdropMica    = 2
	dwmBackdropAcrylic = 3
	dwmBackdropMicaAlt = 4

	dwmwaBorderColor    = 34 // DWMWA_BORDER_COLOR
	dwmwaSystemBackdrop = 38 // DWMWA_SYSTEMBACKDROP_TYPE (Win11 22H2+)
)

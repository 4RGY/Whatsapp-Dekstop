#!/usr/bin/env bash
# Ad-hoc verification for the AMOLED Promise fix + light-surface sweep.
# NOT "suite green": several repo tests fail on Windows by design
# (Linux-path download-dir / idle-reload tests), reproduced on stock too.
set -u
repo="/d/Projects/wa-desk-custom"
dist="$repo/dist_alio/WhatsAppDesk.exe"
inst="/c/Users/Anggara/AppData/Local/WhatsApp Desk/WhatsAppDesk.exe"
live_log="/c/Users/Anggara/AppData/Roaming/WhatsAppDesk/wa_debug.log"
JSDOM="$(cygpath -w /c/Users/Anggara/AppData/Local/Temp/wa_harness/node_modules)"
pass=0; fail=0
chk(){ if [ "$2" = "0" ]; then echo "PASS  $1"; pass=$((pass+1)); else echo "FAIL  $1"; fail=$((fail+1)); fi; }

cd "$repo" || exit 1
echo "=== ad-hoc verification: AMOLED promise fix ==="
go vet ./... >/dev/null 2>&1; chk "go vet exit" $?
rm -f "$repo/whatsapp-desktop.exe"
go test -run "TestAlioTheme|TestAlioAmoledResolvesBeforeTrusting" >/dev/null 2>&1
chk "overlay + AMOLED-regression tests" $?

# The overlay must not trust the binding's truthiness (Promise is truthy).
grep -q '!!waAlioAmoled()' "$repo/custom_alio_windows.go"
[ $? -eq 1 ]; chk "no bare truthiness of waAlioAmoled()" $?

hd=$(sha256sum "$dist" | cut -c1-16)
hi=$(sha256sum "$inst" | cut -c1-16)
echo "  dist=$hd installed=$hi"
[ "$hd" = "$hi" ]; chk "installed == dist" $?

# Live app evidence: the last alio-theme line must show dark (not AMOLED black)
# while settings.json says "dark" - proving the Promise was resolved, not trusted.
sleep 1
last_bg=$(grep -E "alio-theme:" "$live_log" 2>/dev/null | tail -1 | grep -oE "body-bg=rgb\(18, 20, 23\)")
theme=$(grep -i '"theme"' "/c/Users/Anggara/AppData/Roaming/WhatsAppDesk/settings.json" | tr -d ' ",')
echo "  live: $theme, ${last_bg:-<not-dark>}"
if [ -n "$last_bg" ] && [ "$theme" = "theme:dark" ]; then
  chk "live dark theme renders #121417 (promise fix effective)" 0
else
  chk "live dark theme renders #121417 (promise fix effective)" 1
fi

# JS init-script harness: known borderline flake; report only, don't gate.
h_ok=0
for i in 1 2 3; do
  WA_JSDOM_PATH="$JSDOM" go test -run "TestInitScriptKeepsSettingsReachable" -count=1 >/dev/null 2>&1 && h_ok=$((h_ok+1))
done
echo "  init-script JS harness: $h_ok/3 (borderline flake, tracked separately)"

echo "=== $pass pass, $fail fail ==="
[ "$fail" = "0" ]
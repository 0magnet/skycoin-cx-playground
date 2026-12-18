#!/bin/sh
# Writes tests/games-<game>, one test per game of examples/games: the page
# picks it from the Games group of the example list and runs it. A graphical
# game must draw more than one color, change its picture when keys are sent
# to the canvas and exit 0 when the stop button closes its window. A
# terminal game is run with input and must print its winning line.
set -e
cd "$(dirname "$0")"
probe='(() => { const c = document.getElementById("cxfx-canvas"); const t = document.createElement("canvas"); t.width = c.width; t.height = c.height; const x = t.getContext("2d"); x.drawImage(c, 0, 0); const d = x.getImageData(0, 0, t.width, t.height).data; const colors = new Set(); for (let i = 0; i < d.length; i += 4 * 61) colors.add((d[i] << 16) | (d[i + 1] << 8) | d[i + 2]); return (colors.size >= 2 ? "drawn, " : "blank, ") + colors.size + " colors"; })()'
hash='(() => { const c = document.getElementById("cxfx-canvas"); const t = document.createElement("canvas"); t.width = c.width; t.height = c.height; const x = t.getContext("2d"); x.drawImage(c, 0, 0); const d = x.getImageData(0, 0, t.width, t.height).data; let h = 0; for (let i = 0; i < d.length; i += 4 * 7) h = (h * 31 + d[i] + d[i + 1] * 3 + d[i + 2] * 7) | 0; return "picture " + h; })()'
turned='(() => { const c = document.getElementById("cxfx-canvas"); const t = document.createElement("canvas"); t.width = c.width; t.height = c.height; const x = t.getContext("2d"); x.drawImage(c, 0, 0); const p = (px, py) => Array.from(x.getImageData(px, py, 1, 1).data).join(","); let found = false; for (let row = 2; row <= 11; row++) { if (p(585, row * 30 + 15) !== p(525, 105)) { found = true; } } return found ? "head at the right wall" : "no head at the right wall"; })()'
# game kind ready-text|keys. A graphical game prints ready-text when its
# loop starts, and the keys are sent to the canvas after a click on it.
games="
contest-elim terminal
font-demo graphics BITMAP FONT: click|ArrowRight Enter ArrowUp
snake graphics SNAKE: click|ArrowRight
flappy-cat graphics FLAPPY CAT: click|ArrowUp
dropstack graphics DROPSTACK: click|ArrowLeft ArrowLeft ArrowUp Space
brick-breaker graphics BRICK BREAKER: click|ArrowRight Space
gem-vault graphics GEM VAULT: click|ArrowLeft ArrowLeft ArrowLeft ArrowLeft ArrowLeft ArrowLeft ArrowLeft ArrowLeft
"
printf '%s\n' "$games" | while read -r game kind rest; do
	[ -n "$game" ] || continue
	ready=${rest%%|*}
	keys=${rest#*|}
	settle=1500
	ready_wait=2600
	[ "$game" = snake ] && settle=3500 && ready_wait=600
	d=tests/games-$game
	mkdir -p "$d"
	{
		echo "# Written by games-tests.sh. Runs examples/games/$game from the example list."
		echo "open /"
		echo "wait-text #status Ready."
		echo "wait-eval document.querySelector('#list optgroup[label=\"Games\"]')?.children.length > 0"
		echo "eval (() => { const l = document.getElementById(\"list\"); document.getElementById(\"code\").value = \"\"; l.value = \"games/$game\"; l.dispatchEvent(new Event(\"change\")); })()"
		echo "wait-eval document.getElementById(\"code\").value.includes(\"package main\")"
		if [ "$kind" = terminal ]; then
			echo "click #runinput"
			echo "wait-eval document.getElementById(\"input\").disabled === false"
			echo "click #input"
			echo "type 1"
			echo "key Enter"
			echo "type 2"
			echo "key Enter"
			echo "type done"
			echo "key Enter"
			echo "key Enter Enter Enter Enter Enter Enter Enter Enter Enter Enter"
			echo "wait-text #status Exit status"
			echo "wait 500"
			echo "screenshot after"
		else
			echo "click #run"
			echo "wait-text #output $ready"
			echo "wait $ready_wait"
			echo "eval document.getElementById(\"cxfx-canvas\").scrollIntoView()"
			echo "screenshot drawn"
			echo "eval-save colors $probe"
			echo "eval-save before $hash"
			echo "click #cxfx-canvas"
			echo "key $keys"
			echo "wait $settle"
			echo "eval document.getElementById(\"cxfx-canvas\").scrollIntoView()"
			echo "screenshot after"
			echo "eval-save after $hash"
			# snake starts moving up from the middle, ArrowRight sends it to the right wall
			[ "$game" = snake ] && echo "eval-save turned $turned"
			echo "click #stop"
			echo "wait-text #status Exit status"
		fi
		echo "eval-save status document.getElementById(\"status\").textContent"
		echo "eval-save output document.getElementById(\"output\").textContent"
	} >"$d/steps.txt"
	if [ "$kind" = terminal ]; then
		printf 'contains output.txt WINNER chose #\ncontains status.txt Exit status 0\npng after\n' >"$d/expect.txt"
	else
		printf 'contains colors.txt drawn\ncontains status.txt Exit status 0\ndiffers before.txt after.txt\npng drawn\npng after\n' >"$d/expect.txt"
		[ "$game" = snake ] && printf 'contains turned.txt head at the right wall\ncontains output.txt Score: 0\n' >>"$d/expect.txt"
	fi
done

#!/bin/sh
# Writes tests/opengl-<example>, one test per program of examples/opengl:
# the page picks it from the OpenGL group of the example list and runs it on
# the canvas with WebGL2. A program that draws must draw more than one color
# and exit 0 when the stop button closes its window. A program that cannot
# run in the browser must fail with the text after its name below.
set -e
cd "$(dirname "$0")"
fails="
text.cx sys/gltext is not in the browser build
conways-game-of-life.cx expected input argument of type '[]ui8'
conways-game-of-life-gc.cx expected input argument of type '[]ui8'
"
probe='(() => { const c = document.getElementById("cxfx-canvas"); const t = document.createElement("canvas"); t.width = c.width; t.height = c.height; const x = t.getContext("2d"); x.drawImage(c, 0, 0); const d = x.getImageData(0, 0, t.width, t.height).data; const colors = new Set(); for (let i = 0; i < d.length; i += 4 * 61) colors.add((d[i] << 16) | (d[i + 1] << 8) | d[i + 2]); return (colors.size >= 2 ? "drawn, " : "blank, ") + colors.size + " colors"; })()'
for path in ../examples/opengl/*.cx; do
	f=$(basename "$path")
	d=tests/opengl-${f%.cx}
	mkdir -p "$d"
	fail=$(printf '%s\n' "$fails" | awk -v f="$f" '$1 == f { sub(/^[^ ]+ /, ""); print }')
	{
		echo "# Written by opengl-tests.sh. Runs examples/opengl/$f from the example list."
		echo "open /"
		echo "wait-text #status Ready."
		echo "wait-eval document.querySelector('#list optgroup[label=\"OpenGL\"]')?.children.length > 0"
		echo "eval (() => { const l = document.getElementById(\"list\"); document.getElementById(\"code\").value = \"\"; l.value = \"opengl/$f\"; l.dispatchEvent(new Event(\"change\")); })()"
		echo "wait-eval document.getElementById(\"code\").value.includes(\"sys/gl\")"
		echo "click #run"
		if [ -n "$fail" ]; then
			echo "wait-text #status Exit status"
		else
			echo "wait-text #status Running on the canvas"
			echo "wait 2500"
			echo "screenshot drawn"
			echo "eval-save colors $probe"
			echo "click #stop"
			echo "wait-text #status Exit status"
		fi
		echo "eval-save status document.getElementById(\"status\").textContent"
		echo "eval-save output document.getElementById(\"output\").textContent"
	} >"$d/steps.txt"
	if [ -n "$fail" ]; then
		printf 'contains output.txt %s\n' "$fail" >"$d/expect.txt"
	else
		printf 'contains colors.txt drawn\ncontains status.txt Exit status 0\npng drawn\n' >"$d/expect.txt"
	fi
done

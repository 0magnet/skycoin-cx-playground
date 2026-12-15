const helloWorld = `package main

import "sys/string"

func main() {
    string.PrintLine("Hello, World!")
}`;

// A run longer than this is killed, compile included. An OpenGL program
// draws until it is stopped, so it has no limit.
const timeoutMs = 20000;

// The system libraries every run may call. The browser is the sandbox: file
// is bottle's in-memory filesystem, which --file-system=os opens instead of
// an empty ram disk. graphics is added for an OpenGL program.
const libraries = "file,cipher,clock,random";

const $ = (id) => document.getElementById(id);
const code = $("code");
const output = $("output");
const status = $("status");
code.value = helloWorld;

// Tab inserts four spaces instead of leaving the text area.
code.addEventListener("keydown", (e) => {
    if (e.key !== "Tab") {
        return;
    }
    e.preventDefault();
    code.setRangeText("    ", code.selectionStart, code.selectionEnd, "end");
});

// The example groups: the top level of examples, then examples/opengl,
// whose programs draw on the canvas with WebGL2.
const groups = [
    {label: "Examples", folder: ""},
    {label: "OpenGL", folder: "opengl/"},
];
Promise.all(groups.map((g) => fetch("examples/" + g.folder + "index.json").then((r) => r.json()).catch(() => [])))
    .then((lists) => {
        lists.forEach((names, i) => {
            const group = document.createElement("optgroup");
            group.label = groups[i].label;
            for (const n of names) {
                group.appendChild(new Option(n, groups[i].folder + n));
            }
            $("list").appendChild(group);
        });
    });

$("list").addEventListener("change", (e) => {
    const name = e.target.value;
    if (name === "Hello, World") {
        code.value = helloWorld;
        return;
    }
    fetch("examples/" + name.split("/").map(encodeURIComponent).join("/")).then((r) => r.text()).then((t) => { code.value = t; });
});

// cx runs as a bottle process: a fresh wasm instance per run, so the
// compiler's global state and its os.Exit on errors end with the run.
proc.registerURL("/bin/cx", "cx.wasm");
// cxcorefile runs the CX IR form, a file cx build made, with no parser.
proc.registerURL("/bin/cxcorefile", "cxcorefile.wasm");
jsfs.mkdirp("/home/cx");
const env = {PATH: "/bin", HOME: "/home/cx", USER: "cx", CXPATH: "/home/cx/cx"};
const offThread = globalThis.crossOriginIsolated === true;
status.textContent = offThread ? "Ready." :
    "Ready. The page is not cross-origin isolated, so a program that never ends cannot be stopped.";

// usesGraphics reports whether the program imports sys/gl or sys/glfw.
const usesGraphics = (source) => /import\s+"sys\/(gl|glfw|gltext)"/.test(source);

// The textures and fonts of the OpenGL examples, copied once into
// /home/cx, the working directory the examples load them from.
let assetsCopied = null;
function assetsCopy() {
    if (!assetsCopied) {
        assetsCopied = fetch("examples/opengl/assets.json").then((r) => r.json()).then((files) =>
            Promise.all(files.map((f) => fetch("examples/opengl/" + f).then((r) => r.arrayBuffer()).then((b) => {
                jsfs.mkdirp("/home/cx/" + f.split("/").slice(0, -1).join("/"));
                jsfs.writeFile("/home/cx/" + f, new Uint8Array(b));
            })))).catch(() => {});
    }
    return assetsCopied;
}

// canvasFresh puts a new canvas in place of the old one, so the event
// listeners of the last program go with it, and shows it.
function canvasFresh() {
    const old = $("cxfx-canvas");
    const canvas = old.cloneNode(false);
    old.replaceWith(canvas);
    canvas.hidden = false;
    globalThis.cxfxCanvas = canvas;
    return canvas;
}

let current = null;

function setBusy(busy) {
    $("run").disabled = busy;
    $("runinput").disabled = busy;
    $("ast").disabled = busy;
    $("stop").disabled = !busy;
}

// run starts cx with args and the editor contents as /home/cx/main.cx. The
// result is also kept on window.cxLast. With withInput the program runs on
// the page thread, since a Worker child's stdin reads EOF, and each line of
// the input box goes to its stdin, which CX read() returns. An OpenGL
// program runs on the page thread too, where the canvas is: it gives the
// page its event loop at each glfw.SwapBuffers, and the stop button asks
// its window to close before it is killed.
async function run(args, withInput) {
    if (current) {
        return current;
    }
    const graphics = usesGraphics(code.value) && !args.includes("-ast");
    let canvas = null;
    if (graphics) {
        await assetsCopy();
        canvas = canvasFresh();
    } else {
        $("cxfx-canvas").hidden = true;
    }
    jsfs.writeFile("/home/cx/main.cx", code.value + "\n");
    output.textContent = "";
    const sink = () => {
        const dec = new TextDecoder();
        return (b) => { output.textContent += dec.decode(b, {stream: true}); };
    };
    const spawn = offThread && !withInput && !graphics ? proc.spawnWorker : proc.spawn;
    const enable = "--enable=" + libraries + (graphics ? ",graphics" : "");
    const start = performance.now();
    const h = spawn({argv: ["cx", "--file-system=os", enable, ...args, "/home/cx/main.cx"], env, cwd: "/home/cx", stdout: sink(), stderr: sink(),
        stdin: withInput ? "pipe" : undefined});
    let timedOut = false;
    const timer = graphics ? 0 : setTimeout(() => { timedOut = true; h.kill(true); }, timeoutMs);
    $("stop").onclick = () => {
        if (!canvas) {
            h.kill(true);
            return;
        }
        canvas.dispatchEvent(new Event("cxfxclose"));
        setTimeout(() => h.kill(true), 2000);
    };
    const input = $("input");
    if (withInput) {
        input.disabled = false;
        input.focus();
        input.onkeydown = (e) => {
            if (e.key !== "Enter") {
                return;
            }
            e.preventDefault();
            output.textContent += input.value + "\n";
            h.stdin.write(new TextEncoder().encode(input.value + "\n"));
            input.value = "";
        };
    }
    setBusy(true);
    status.textContent = graphics ? "Running on the canvas below. Click it for keys and the mouse." : "Running...";
    current = h.exited.then((c) => new Promise((res) => setTimeout(() => res(c), 0))).then((c) => {
        clearTimeout(timer);
        const ms = Math.round(performance.now() - start);
        status.textContent = timedOut ? "Stopped after " + timeoutMs / 1000 + " s." :
            "Exit status " + c + ", " + ms + " ms.";
        setBusy(false);
        input.disabled = true;
        input.onkeydown = null;
        current = null;
        window.cxLast = {exit: c, timedOut, ms, output: output.textContent};
        return window.cxLast;
    });
    return current;
}

$("run").addEventListener("click", () => run([]));
$("runinput").addEventListener("click", () => run([], true));
$("ast").addEventListener("click", () => run(["-ast"]));

// cxCommand runs a command line of cx in a Worker, for TERM and for the agent
// of DEEPLINE. It gives cx no flag of the user, so a program reaches no files,
// no network and no key.
(function () {
    "use strict";

    const millisecondsMax = 60000;
    const outputCharactersMax = 1000000;
    const usage = "DEEPLINE runs only cx with its files: cx FILE.cx, cx check FILE.cx, " +
        "cx build -o FILE FILE.cx and cxcorefile FILE, with ++ before an argument of the program";
    // cx build writes the program after a core. No core can read its own file
    // in a browser, so cxcorefile runs the program and a text is enough here.
    const coreStandInPath = "/tmp/cx-build-core-stand-in.txt";
    const coreStandInText = "Made by cx build in DEEPLINE, run it with cxcorefile.\n";
    // Without this the prints wait in a buffer, and a stop would lose them.
    const outputModeFlag = "--output-mode=instant";
    // An error of the compiler has a line, and maybe a column, then a space. An
    // error of a run has a comma there.
    const compileErrorPattern = /^error: \S+?:\d+(:\d+)? /gm;

    let coreFileLoaded = null;

    // coreFileLoad fetches cxcorefile the first time that a built file runs.
    function coreFileLoad() {
        coreFileLoaded = coreFileLoaded || proc.compileURL("cxcorefile.wasm").then(
            (module) => proc.registerModule("/bin/cxcorefile", module),
            (error) => {
                coreFileLoaded = null;
                throw error;
            });
        return coreFileLoaded;
    }

    function fileRead(path) {
        try {
            return jsfs.readFile(path);
        } catch {
            return null;
        }
    }

    // argumentsMake checks a command line and returns the arguments of the
    // process. Every file is below the home folder and in no refused one.
    function argumentsMake(desktop, folder, commandText) {
        const [name, ...words] = commandText.trim().split(/\s+/);
        const operation = name === "cx" && ["check", "build"].includes(words[0]) ? words.shift() : "run";
        const pathMake = (word) => {
            if (!/^[\w./~][\w./~-]*$/.test(word)) {
                throw new Error(usage);
            }
            const path = agentControl.pathCheck(desktop, /^[/~]/.test(word) ? word : folder + "/" + word);
            const pathInFolder = path.startsWith(folder + "/") ? path.slice(folder.length + 1) : path;
            return {path, shown: pathInFolder.startsWith("-") ? path : pathInFolder};
        };
        const present = ({path, shown}) => {
            if (fileRead(path) === null) {
                throw new Error("there is no file " + shown);
            }
            return shown;
        };
        const sourceMake = (word) => {
            if (!word.endsWith(".cx")) {
                throw new Error(usage);
            }
            return present(pathMake(word));
        };
        const programArguments = words.filter((word) => word.startsWith("++"));
        const files = words.filter((word) => !word.startsWith("++"));
        if (files.length === 0 || (operation !== "run" && programArguments.length > 0)) {
            throw new Error(usage);
        }
        if (name === "cxcorefile" && files.length === 1) {
            return ["cxcorefile", present(pathMake(files[0])), ...programArguments];
        }
        if (name !== "cx") {
            throw new Error(usage);
        }
        if (operation === "check") {
            return ["cx", "--ast", ...files.map(sourceMake)];
        }
        if (operation === "run") {
            return ["cx", outputModeFlag, ...files.map(sourceMake), ...programArguments];
        }
        const option = files.indexOf("-o");
        if (option < 0 || files.length < 3 || option === files.length - 1) {
            throw new Error(usage);
        }
        const [, builtWord] = files.splice(option, 2);
        const built = pathMake(builtWord);
        const old = fileRead(built.path);
        if (old !== null && !new TextDecoder().decode(old.slice(0, coreStandInText.length)).startsWith(coreStandInText)) {
            throw new Error(built.shown + " is a file that cx build did not make, so it stays as it is");
        }
        return ["cx", "build", outputModeFlag, "--core", coreStandInPath, "-o", built.shown, ...files.map(sourceMake)];
    }

    // start runs a command line in folder, or throws when it is refused.
    // onOutput gets each text and its kind, "text" or "error". stop(reason) ends
    // the program. ended resolves {text, outputs}, where outputs are the
    // numbers for a score.
    function start(desktop, folder, commandText, onOutput) {
        const processArguments = argumentsMake(desktop, folder, commandText);
        let process = null;
        let stopReason = "";
        let text = "";
        let errorText = "";
        let stopAnnounce = null;
        const stopped = new Promise((resolve) => { stopAnnounce = resolve; });

        function stop(reason) {
            stopReason = stopReason || reason;
            stopAnnounce();
            process?.kill();
        }

        function sinkMake(kind) {
            const decoder = new TextDecoder();
            return (bytes) => {
                const part = decoder.decode(bytes, {stream: true});
                if (stopReason !== "") {
                    return;
                }
                text += part;
                if (kind === "error") {
                    errorText += part;
                }
                onOutput?.(kind, part);
                if (text.length > outputCharactersMax) {
                    stop("output-limit");
                }
            };
        }

        async function run() {
            if (processArguments[0] === "cxcorefile") {
                await Promise.race([coreFileLoad(), stopped]);
            }
            jsfs.writeFile(coreStandInPath, coreStandInText);
            const startMilliseconds = performance.now();
            let exitStatus = 130;
            if (stopReason === "") {
                process = proc.spawnWorker({
                    argv: processArguments, env: {PATH: "/bin", HOME: desktop.home, USER: "cx"}, cwd: folder,
                    // The tree that a check prints is of no use here.
                    stdout: processArguments[1] === "--ast" ? () => {} : sinkMake("text"), stderr: sinkMake("error"),
                });
                const timer = setTimeout(stop, millisecondsMax, "time-limit");
                exitStatus = await process.exited;
                clearTimeout(timer);
            }
            const elapsedMilliseconds = Math.round(performance.now() - startMilliseconds);
            // The last output arrives after the exit.
            await new Promise((resolve) => setTimeout(resolve, 0));
            const compileErrors = exitStatus === 1 && processArguments[0] === "cx" ? errorText.match(compileErrorPattern) || [] : [];
            return {
                text,
                outputs: {
                    output_exit_status_code: exitStatus,
                    output_compile_error_count: compileErrors.length,
                    output_elapsed_milliseconds: elapsedMilliseconds,
                    // "user", "time-limit", "output-limit", or empty when it ended by itself.
                    output_stop_reason: stopReason,
                },
            };
        }

        return {stop, ended: run()};
    }

    // stopText says why a program was stopped.
    function stopText(reason) {
        return {
            "": "",
            "user": "stopped",
            "time-limit": "stopped after " + millisecondsMax / 1000 + " seconds",
            "output-limit": "stopped, it printed more than " + outputCharactersMax + " characters",
        }[reason];
    }

    globalThis.cxCommand = {start, stopText};
})();

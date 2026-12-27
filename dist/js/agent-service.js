// agentService runs cx-agent, a program of its own in a Worker, for the agent
// window of a desktop. The agent calls its desktop tool through two files,
// and agentControl answers them. The page sees only the talk.
(function () {
    "use strict";

    const folder = "/tmp/cx-agent";
    const requestPath = folder + "/request.json";
    const answerPath = folder + "/answer.json";
    const programPath = "/opt/cx-agent/cx-agent.wasm";
    const requestPollMilliseconds = 30;
    // What a new task tells the model of the talk so far, in characters.
    const talkSizeMax = 8000;
    const standInText = "No model backend is set, so a stand-in answered, which understands no text. " +
        "Start the example task, or set a backend to talk with a model.";

    const exampleRequest = "Open a terminal and move it. Write a small CX program and run it. Then close the terminal.";
    const exampleProgram = 'package main\n\nimport "sys/string"\n\nfunc main() {\n\tstring.PrintLine("Hello from the agent")\n}\n';
    // The inputs of the desktop tool in each step of the stand-in model.
    const exampleSteps = [
        [{operation: "window_open", application: "terminal"}],
        [{operation: "window_move", window: "terminal", x: 120, y: 160}, {operation: "window_list"}],
        [{operation: "file_write", path: "agent-hello.cx", content: exampleProgram}],
        [{operation: "program_run", command: "cx agent-hello.cx"}],
        [{operation: "screen_text", window: "terminal"}],
        [{operation: "window_close", window: "terminal"}],
    ];
    const exampleAnswer = "This was an example with fixed steps, no model was asked. The lines above show what each step gave.";
    // How much of an answer of the desktop the talk shows, in characters.
    const resultSizeMax = 300;

    let desktop = null;
    let process = null;
    let task = null;
    const talk = []; // {kind: "user", "agent", "tool", "result", "note" or "error", text}
    const listeners = [];

    function talkAdd(kind, text) {
        talk.push({kind, text});
        changed();
    }

    function changed() {
        listeners.slice().forEach((listener) => listener());
    }

    // desktopSet names the desktop of this page: home, foldersRefused,
    // applications, applicationsWithPath and control(command), which resolves
    // the text of the answer. stop() ends its programs, and secretsHide(text)
    // takes secrets out of an answer.
    function desktopSet(newDesktop) {
        desktop = newDesktop;
        proc.registerURL(programPath, "cx-agent.wasm");
    }

    // taskText is what the model gets: the task after the talk so far. The
    // stand-in model has no use for the talk and follows the steps in text.
    function taskText(text, backend) {
        if (backend === "") {
            return text.includes("[[") ? text : text + "\n[[say " + standInText + "]]";
        }
        const lines = talk.filter((entry) => entry.kind === "user" || entry.kind === "agent")
            .map((entry) => (entry.kind === "user" ? "User: " : "You: ") + entry.text);
        if (lines.length === 0) {
            return text;
        }
        return "The talk so far:\n" + lines.join("\n").slice(-talkSizeMax) + "\n\nThe new task of the user:\n" + text;
    }

    function requestRead() {
        try {
            return JSON.parse(new TextDecoder().decode(jsfs.readFile(requestPath)));
        } catch {
            // No request yet, or one that is not written to its end.
            return null;
        }
    }

    // requestsAnswer answers one call after the other until the task ends.
    async function requestsAnswer(running) {
        let answered = 0;
        while (task === running && !running.stopped) {
            const request = requestRead();
            if (request === null || request.number !== answered + 1) {
                await new Promise((resolve) => setTimeout(resolve, requestPollMilliseconds));
                continue;
            }
            const text = await agentControl.run(desktop, running, request.input, (title) => talkAdd("tool", title));
            if (task !== running) {
                return;
            }
            talkAdd("result", text.length > resultSizeMax ? text.slice(0, resultSizeMax) + " ..." : text);
            answered++;
            jsfs.writeFile(answerPath, JSON.stringify({number: answered, text}));
        }
    }

    // backendReach fails when the page cannot reach the backend. The browser
    // may ask the user here, since it does not ask for a program in a Worker.
    async function backendReach(backend) {
        try {
            await fetch(backend);
        } catch {
            throw new Error("The backend " + backend + " does not answer. Is backendstore serve running there, with -allow-origin " + location.origin +
                "? The browser must also allow this page to reach this computer.");
        }
    }

    // failureText says why a run failed, in words of the user.
    function failureText(code, errorText) {
        const errors = errorText.split("\n").filter((line) => line !== "" && !line.startsWith("warning:"));
        return "The agent ended with status " + code + ". " + errors.slice(-3).join("\n");
    }

    // start gives the agent a task. shownText is what the talk shows of it.
    async function start(text, shownText) {
        if (task || text.trim() === "") {
            return;
        }
        const running = {allowAll: false, stopped: false};
        const backend = agentSetting.backendRead();
        const modelText = taskText(text, backend);
        task = running;
        talkAdd("user", shownText || text);
        let output = "";
        let errorText = "";
        let startError = "";
        let code = 1;
        try {
            if (!globalThis.crossOriginIsolated) {
                throw new Error("the page is not cross-origin isolated, so it cannot start the agent. Load it again");
            }
            if (backend !== "") {
                await backendReach(backend);
                if (running.stopped) {
                    throw new Error("stopped");
                }
            }
            jsfs.mkdirp(folder + "/work");
            jsfs.writeFile(requestPath, "");
            const outputDecoder = new TextDecoder();
            const errorDecoder = new TextDecoder();
            process = proc.spawnWorker({
                path: programPath,
                argv: ["cx-agent", "--desktop-folder=" + folder, ...(backend === "" ? ["--model-stand-in"] : []),
                    "--enable=file,net,osproc,clock", "cx-agent", "++model-backend-url=" + (backend || "http://stand-in"), "++task=" + modelText],
                env: {PATH: "/bin", HOME: folder, TMPDIR: "/tmp"},
                cwd: folder + "/work",
                stdout: (bytes) => { output += outputDecoder.decode(bytes, {stream: true}); },
                stderr: (bytes) => { errorText += errorDecoder.decode(bytes, {stream: true}); },
            });
            requestsAnswer(running);
            code = await process.exited;
        } catch (error) {
            startError = error.message;
        }
        process = null;
        agentPermission.cancel();
        // The last output arrives after the exit.
        await new Promise((resolve) => setTimeout(resolve, 0));
        const failure = startError || (code !== 0 ? failureText(code, errorText) : "");
        task = null;
        if (running.stopped) {
            talkAdd("note", "Stopped.");
        } else if (failure !== "") {
            talkAdd("error", failure);
        } else {
            talkAdd("agent", output.trim());
        }
    }

    // exampleStart runs the example of the desktop. A model gets it in words,
    // and the stand-in model also gets the steps.
    function exampleStart() {
        const steps = [...exampleSteps.map((inputs) => inputs.map((input) => "[[tool desktop " + JSON.stringify(input) + "]]").join(" ")),
            "[[say " + exampleAnswer + "]]"].join("[[then]]");
        return start(agentSetting.backendRead() === "" ? exampleRequest + "\n" + steps : exampleRequest, exampleRequest);
    }

    // stop ends the agent and the program that it runs.
    function stop() {
        if (!task) {
            return;
        }
        task.stopped = true;
        agentPermission.cancel();
        desktop.stop();
        if (process) {
            process.kill();
        }
    }

    // view is what an agent window shows.
    function view() {
        return {talk: talk.slice(), running: task !== null, backend: agentSetting.backendRead()};
    }

    globalThis.agentService = {
        desktopSet, start, exampleStart, stop, view,
        changeListen: (listener) => { listeners.push(listener); },
        changeUnlisten: (listener) => { listeners.splice(listeners.indexOf(listener), 1); },
    };
})();

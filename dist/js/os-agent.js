// osAgent joins DEEPLINE to the agent. DEEPLINE gets a command as a file and
// answers in another, see src/cxoscontrol of examples/cxos. The page starts
// programs, as CX in DEEPLINE cannot.
(function () {
    "use strict";

    const home = "/home/cx";
    // DEEPLINE reaches only files below its home folder.
    const linkFolder = home + "/deepline/agent-link";
    const requestPath = linkFolder + "/request.txt";
    const answerPath = linkFolder + "/answer.txt";
    const secretFolder = home + "/skychat";
    const answerMillisecondsMax = 10000;
    const programMillisecondsMax = 60000;

    let requestNumber = 0;
    let program = null;

    function fileText(path) {
        const bytes = jsfs.readFile(path);
        return bytes === null ? "" : new TextDecoder().decode(bytes);
    }

    // windowControl gives a command to DEEPLINE and waits for its answer.
    async function windowControl(command) {
        requestNumber++;
        const lines = ["number " + requestNumber];
        for (const field of ["operation", "window", "application", "x", "y"]) {
            if (command[field] !== undefined) {
                lines.push(field + " " + command[field]);
            }
        }
        jsfs.mkdirp(linkFolder);
        jsfs.writeFile(requestPath, lines.join("\n") + "\nend\n");
        const start = performance.now();
        while (performance.now() - start < answerMillisecondsMax) {
            const [number, failed, ...text] = fileText(answerPath).split("\n");
            // The last two parts are the line end and the text after it.
            if (number === "number " + requestNumber && text.length >= 2 && text.at(-2) === "end") {
                const answer = text.slice(0, -2).join("\n");
                if (failed === "failed yes") {
                    throw new Error(answer);
                }
                return answer;
            }
            await new Promise((resolve) => setTimeout(resolve, 20));
        }
        throw new Error("DEEPLINE did not answer");
    }

    // programRun runs "cx FILE.cx ...". It takes no flags of cx, so a program
    // of the agent reaches no files, no network and no key of the user.
    async function programRun(command) {
        const [name, ...words] = command.command.trim().split(/\s+/);
        const files = words.filter((word) => !word.startsWith("++"));
        if (name !== "cx" || files.length === 0 || files.some((file) => !/^[\w./~][\w./~-]*\.cx$/.test(file))) {
            throw new Error("DEEPLINE runs only cx with its files, such as cx hello.cx, and ++ before an argument of the program");
        }
        let output = "";
        const decoder = new TextDecoder();
        const sink = (bytes) => { output += decoder.decode(bytes, {stream: true}); };
        const running = proc.spawnWorker({
            argv: ["cx", ...words.map((word) => (word.startsWith("++") ? word : agentControl.pathCheck(desktop, word)))],
            env: {PATH: "/bin", HOME: home, USER: "cx"},
            cwd: command.directory, stdout: sink, stderr: sink,
        });
        program = running;
        const timer = setTimeout(() => {
            output += "\nstopped after " + programMillisecondsMax / 1000 + " seconds";
            running.kill();
        }, programMillisecondsMax);
        const code = await running.exited;
        clearTimeout(timer);
        program = null;
        return "exit status " + code + "\n" + output;
    }

    // secretsHide takes the secret key of SKYCHAT out of a text, also when a
    // window shows it on more than one line.
    function secretsHide(text) {
        let names = [];
        try {
            names = jsfs.sync.readdir(secretFolder);
        } catch {
            // SKYCHAT has no key yet.
        }
        for (const name of names) {
            for (const secret of fileText(secretFolder + "/" + name).match(/[0-9a-fA-F]{32,}/g) || []) {
                text = text.replace(new RegExp([...secret].join("\\s*"), "gi"), "(secret key hidden)");
            }
        }
        return text;
    }

    const desktop = {
        home,
        foldersRefused: [secretFolder, linkFolder],
        applications: ["terminal", "files", "pulse", "trace", "beveldesk", "about", "skychat", "editor"],
        applicationsWithPath: [],
        control: (command) => (command.operation === "program_run" ? programRun(command) : windowControl(command)),
        stop: () => program?.kill(),
        secretsHide,
    };
    agentService.desktopSet(desktop);
    // The browser tests use the same commands.
    globalThis.osControl = windowControl;

    // The window AGENT of DEEPLINE shows the talk, see src/cxosagent.
    const viewPath = linkFolder + "/view.txt";
    const actionPath = linkFolder + "/action.txt";
    const viewLineCountMax = 200;
    const actionMillisecondsBetween = 100;

    // viewWrite writes the end of the talk. The font of DEEPLINE has only the
    // ASCII characters.
    function viewWrite() {
        const view = agentService.view();
        const lines = view.talk.flatMap(({kind, text}) => {
            const shown = kind === "user" ? "> " + text : kind === "tool" ? "- " + text : text;
            return shown.trimEnd().split("\n").map((line) => kind + " " + line);
        });
        if (lines.length === 0) {
            lines.push("note The agent can open, move and close windows, read and write your files here and run CX programs. It asks before it writes a file or runs a program.",
                "note ", "note Press EXAMPLE to see it work without a model.");
        }
        jsfs.mkdirp(linkFolder);
        jsfs.writeFile(viewPath, ["running " + (view.running ? "yes" : "no"),
            "failed-request " + (view.failedRequest ? "yes" : "no"),
            "backend " + (view.backend === "" ? "stand-in model, fixed steps only" : "model at " + view.backend),
            ...lines.slice(-viewLineCountMax)].join("\n").replace(/[^\x20-\x7e\n]/gu, "?") + "\n");
    }

    // actionRead does what the user asked for in the window AGENT.
    let actionNumber = 0;
    function actionRead() {
        const [number, action, task, end] = fileText(actionPath).split("\n");
        if (end !== "end" || number === "number " + actionNumber) {
            return;
        }
        actionNumber = Number(number.slice("number ".length));
        switch (action) {
        case "action start":
            agentService.start(task.slice("task ".length));
            break;
        case "action example":
            agentService.exampleStart();
            break;
        case "action failed-request-repeat":
            agentService.failedRequestRepeat();
            break;
        case "action model":
            agentSettingForm.open(viewWrite);
            break;
        case "action stop":
            agentService.stop();
            break;
        }
    }

    agentService.changeListen(viewWrite);
    viewWrite();
    setInterval(actionRead, actionMillisecondsBetween);
})();

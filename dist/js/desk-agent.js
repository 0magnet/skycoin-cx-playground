// deskAgent joins the workstation to the agent, see web/n009_control for what
// the workstation does itself.
(function () {
    "use strict";

    // deskControl runs one command of the workstation and resolves its result
    // {failed, text, exitCode, stdout, stderr}. See web/n009_control.
    globalThis.deskControl = async (command) => JSON.parse(await __cxdeskControl(JSON.stringify(command)));

    const programMillisecondsMax = 60000;
    const programStop = () => deskControl({operation: "program_stop"});

    // control runs a command of the agent, a program for one minute at most.
    async function control(command) {
        const timer = command.operation === "program_run" ? setTimeout(programStop, programMillisecondsMax) : 0;
        const result = await deskControl(command);
        clearTimeout(timer);
        if (result.failed) {
            throw new Error(result.text);
        }
        return result.text;
    }

    agentService.desktopSet({
        home: "/home/user",
        foldersRefused: [],
        applications: ["terminal", "files", "editor", "browser"],
        applicationsWithPath: ["files", "editor"],
        control,
        stop: programStop,
    });
})();

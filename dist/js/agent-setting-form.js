// agentSettingForm shows the setting of agentSetting in a box over the
// desktop, with the command that starts a backend for this page.
(function () {
    "use strict";

    const help = "Without a backend a stand-in model answers. It runs in this page, asks no one and only follows fixed steps.\n\n" +
        "To talk with a real model, run backendstore of skycoin/skycoin-cx-agents on this computer:";
    const keyNote = "Your model key stays in the file that -api-key-file names, on your computer. This page never asks for it and never gets it. " +
        "The browser keeps only the address below, and the agent sends your tasks and what it reads on this desktop to the model behind it.";

    function elementAdd(parent, tag, text) {
        const element = document.createElement(tag);
        element.textContent = text;
        parent.append(element);
        return element;
    }

    // commandText is the command that starts a backend for this page.
    function commandText() {
        return "backendstore serve -memo=false -listen 127.0.0.1:18080 -allow-origin " + location.origin +
            " -upstream https://api.anthropic.com/v1/messages -api-key-file KEYFILE";
    }

    // open shows the box. onChange runs after the setting changed.
    function open(onChange) {
        document.getElementById("agent-setting")?.remove();
        const focused = document.activeElement;
        const close = () => {
            box.remove();
            focused?.focus();
        };
        const box = document.createElement("form");
        box.id = "agent-setting";
        box.style.cssText = "position:fixed;left:50%;top:10%;transform:translateX(-50%);z-index:2147483500;box-sizing:border-box;width:min(600px,calc(100% - 24px));max-height:80vh;overflow:auto;padding:14px 16px;background:#1d2030;color:#e6e9f0;border:1px solid #6a7290;border-radius:4px;box-shadow:0 8px 40px #000a;font:13px/1.5 ui-monospace,monospace";
        elementAdd(box, "strong", "Model backend of the agent");
        elementAdd(box, "p", help).style.whiteSpace = "pre-wrap";
        const command = elementAdd(box, "pre", commandText());
        command.style.cssText = "padding:8px;white-space:pre-wrap;overflow-wrap:anywhere;background:#11131c;font:inherit;user-select:text";
        elementAdd(box, "p", keyNote);
        const label = elementAdd(box, "label", "Address of the backend, empty for the stand-in model");
        const input = document.createElement("input");
        input.name = "agent-backend-address";
        input.autocomplete = "off";
        input.spellcheck = false;
        input.placeholder = "http://127.0.0.1:18080";
        input.value = agentSetting.backendRead();
        input.style.cssText = "display:block;box-sizing:border-box;width:100%;margin:4px 0 8px;padding:5px 8px;font:inherit;color:inherit;background:#11131c;border:1px solid #6a7290;border-radius:3px";
        label.append(input);
        const failure = elementAdd(box, "p", "");
        failure.setAttribute("role", "alert");
        failure.style.cssText = "margin:0 0 8px;color:#ff9aa8";
        for (const [text, type] of [["Save", "submit"], ["Cancel", "button"]]) {
            const button = elementAdd(box, "button", text);
            button.type = type;
            button.style.cssText = "margin-right:8px;padding:4px 12px;font:inherit;color:inherit;background:#343a52;border:1px solid #6a7290;border-radius:3px;cursor:pointer";
        }
        box.lastElementChild.onclick = close;
        box.onsubmit = (event) => {
            event.preventDefault();
            const error = agentSetting.backendWrite(input.value);
            failure.textContent = error;
            if (error === "") {
                close();
                onChange?.();
            }
        };
        // The desktop below must not get the keys typed here.
        for (const name of ["keydown", "keyup", "keypress", "paste"]) {
            box.addEventListener(name, (event) => {
                event.stopPropagation();
                if (event.key === "Escape" && name === "keydown") {
                    close();
                }
            });
        }
        document.body.append(box);
        input.focus();
    }

    globalThis.agentSettingForm = {open};
})();

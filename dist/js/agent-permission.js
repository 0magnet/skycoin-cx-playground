// agentPermission asks the user before the agent changes a file or runs a
// program. The box is an element of the page, so neither the agent nor a
// program on a desktop can answer it.
(function () {
    "use strict";

    let pending = null;

    // textVisible shows characters that hide or turn text around as their
    // number, so what the user reads is what will run.
    function textVisible(text) {
        return text.replace(/[^\P{C}\n\t]|[\u2028\u2029]/gu, (character) => "\\u{" + character.codePointAt(0).toString(16) + "}");
    }

    function elementAdd(parent, tag, text) {
        const element = document.createElement(tag);
        element.textContent = text;
        parent.append(element);
        return element;
    }

    // ask shows title and content and resolves "yes", "always" or "no".
    // "always" allows everything until the task ends.
    function ask(title, content) {
        cancel();
        return new Promise((resolve) => {
            const focused = document.activeElement;
            const box = document.createElement("div");
            box.id = "agent-permission";
            box.setAttribute("role", "alertdialog");
            box.setAttribute("aria-label", "The agent asks for permission");
            box.style.cssText = "position:fixed;left:50%;top:12%;transform:translateX(-50%);z-index:2147483600;box-sizing:border-box;width:min(560px,calc(100% - 24px));padding:14px 16px;background:#1d2030;color:#e6e9f0;border:1px solid #e0a63a;border-radius:4px;box-shadow:0 8px 40px #000a;font:13px/1.5 ui-monospace,monospace";
            elementAdd(box, "strong", textVisible(title));
            const contentElement = elementAdd(box, "pre", textVisible(content));
            contentElement.style.cssText = "margin:10px 0;padding:8px;max-height:40vh;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere;background:#11131c;font:inherit";
            const answer = (word) => {
                if (pending && pending.box === box) {
                    pending = null;
                }
                box.remove();
                focused?.focus();
                resolve(word);
            };
            for (const [word, label] of [["yes", "Allow"], ["always", "Allow all in this task"], ["no", "Refuse"]]) {
                const button = elementAdd(box, "button", label);
                button.dataset.answer = word;
                button.style.cssText = "margin-right:8px;padding:4px 12px;font:inherit;color:inherit;background:#343a52;border:1px solid #6a7290;border-radius:3px;cursor:pointer";
                // A script cannot press the button, only a person or the browser.
                button.onclick = (event) => {
                    if (event.isTrusted) {
                        answer(word);
                    }
                };
            }
            pending = {box, answer};
            document.body.append(box);
            // Enter in a terminal must not answer a box that has just opened.
            box.tabIndex = -1;
            box.focus();
        });
    }

    // cancel closes an open box as if the user refused.
    function cancel() {
        if (pending) {
            pending.answer("no");
        }
    }

    globalThis.agentPermission = {ask, cancel};
})();

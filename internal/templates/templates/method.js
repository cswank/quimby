{{define "method.js"}}

var id = "{{.Gadget.ID}}";
var inProgressKey = id + "-in-progress-method";
var currentMethod = null;

function confirmStep(step) {
    var msg = JSON.stringify({
        type: 'method update',
        sender: 'quimby',
        body:step
    });
    ws.send(msg);
}

// startAt runs the current method from step i.  The method runner
// treats a resumed step that isn't a wait as already done, so that
// step's command is sent here first.
function startAt(i) {
    var text = currentMethod.steps[i];
    if (!window.confirm("Start at step " + (i + 1) + ": " + text + "?")) {
        return;
    }
    if (i > 0 && text.indexOf("wait") == -1) {
        doSendCommand(text);
    }
    var msg = JSON.stringify({
        type: 'method',
        sender: 'quimby',
        method: {steps: currentMethod.steps, step: i}
    });
    ws.send(msg);
}

function addStep(ul, text, i, step, time) {
    var li = document.createElement("li");
    li.setAttribute("class", "step");
    var a = document.createElement("a");
    a.text = text;
    if (i < step) {
        a.setAttribute("class", "complete");
    }
    li.appendChild(a);
    if (i == step && text.indexOf("wait for user") == 0) {
        var a2 = document.createElement("a");
        a2.text = "confirm";
        a2.setAttribute("class", "confirm");
        a2.addEventListener("click", function() { confirmStep(text); });
        li.appendChild(a2);
    } else if (i == step && time) {
        var a2 = document.createElement("a");
        a2.setAttribute("class", "confirm");
        a2.text = time;
        li.appendChild(a2);
    }
    if (i != step) {
        var a3 = document.createElement("a");
        a3.text = "start here";
        a3.setAttribute("class", "start-at");
        a3.addEventListener("click", function() { startAt(i); });
        li.appendChild(a3);
    }
    ul.appendChild(li);
}

function showMethod(method) {
	currentMethod = method;
	if (method.step > 0) {
		localStorage.setItem(inProgressKey, JSON.stringify(method));
	}
	
    var ul = document.getElementById("steps");
    while (ul.firstChild) {
        ul.removeChild(ul.firstChild);
    }

    _.each(method.steps, function(step, i) {
        addStep(ul, step, i, method.step, method.time);
    });
}

{{end}}

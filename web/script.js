function sendAction(action) {
    var xhr = new XMLHttpRequest();
    xhr.open("POST", "/api/action", true);
    xhr.setRequestHeader("Content-Type", "application/x-www-form-urlencoded");
    xhr.send("action=" + action);
}

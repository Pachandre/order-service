export function setupWebcoket({ addUuid }) {
    const ws = new WebSocket("/ws");
    ws.addEventListener("message", (e) => {
        const msg = JSON.parse(e.data);
        switch (msg.Type) {
            case "newid": {
                addUuid(msg.Value);
                break;
            }
            case "ids": {
                msg.Value.forEach(addUuid);
                break;
            }
        }
    });
}

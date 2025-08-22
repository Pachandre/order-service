type WSNewUid = {
    Type: "newid";
    Value: string;
};
type WSSuggestions = {
    Type: "ids";
    Value: string[];
};
type Message = WSNewUid | WSSuggestions;

type WebsocketConfig = {
    addUuid: (uuid: string) => void;
};

export function setupWebcoket({ addUuid }: WebsocketConfig) {
    const ws = new WebSocket("/ws");
    ws.addEventListener("message", (e) => {
        const msg: Message = JSON.parse(e.data);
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

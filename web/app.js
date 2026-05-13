const messages = document.getElementById("messages");
const nameInput = document.getElementById("name");
const messageInput = document.getElementById("message");
const sendButton = document.getElementById("send");
const connectionText = document.getElementById("connection-text");
const connectionDot = document.getElementById("connection-dot");
const typingIndicator = document.getElementById("typing-indicator");

const state = {
  socket: null,
  reconnectTimer: null,
  attempts: 0,
};

function setConnection(status, text) {
  connectionDot.classList.remove("online", "offline");
  if (status) connectionDot.classList.add(status);
  connectionText.textContent = text;
}

function appendMessage({ type, user, text, timestamp }) {
  const item = document.createElement("article");
  const self = type === "message" && user === (nameInput.value.trim() || "guest");
  item.className = `message ${type === "system" ? "system" : self ? "self" : ""}`.trim();

  const meta = document.createElement("div");
  meta.className = "meta";

  const who = document.createElement("strong");
  who.textContent = type === "system" ? "System" : user || "guest";

  const when = document.createElement("span");
  when.textContent = timestamp ? new Date(timestamp).toLocaleTimeString() : "";

  meta.appendChild(who);
  meta.appendChild(when);

  const body = document.createElement("div");
  body.className = "body";
  body.textContent = text;

  item.appendChild(meta);
  item.appendChild(body);
  messages.appendChild(item);
  messages.scrollTop = messages.scrollHeight;
}

function handlePayload(raw) {
  if (!raw) return;
  const parts = raw.split("\n").filter(Boolean);
  for (const part of parts) {
    try {
      appendMessage(JSON.parse(part));
    } catch {
      appendMessage({
        type: "system",
        text: part,
        timestamp: new Date().toISOString(),
      });
    }
  }
}

function connect() {
  if (state.socket && state.socket.readyState === WebSocket.OPEN) {
    state.socket.close(1000, "reconnect");
  }
  const user = encodeURIComponent(nameInput.value.trim() || "guest");
  const url = `${location.origin.replace(/^http/, "ws")}/ws?user=${user}`;
  state.socket = new WebSocket(url);

  state.socket.addEventListener("open", () => {
    state.attempts = 0;
    typingIndicator.textContent = "idle";
    if (state.reconnectTimer) {
      clearTimeout(state.reconnectTimer);
      state.reconnectTimer = null;
    }
    setConnection("online", "Connected");
  });

  state.socket.addEventListener("message", (event) => {
    handlePayload(event.data);
  });

  state.socket.addEventListener("close", () => {
    setConnection("offline", "Disconnected, reconnecting...");
    scheduleReconnect();
  });

  state.socket.addEventListener("error", () => {
    setConnection("offline", "Connection error");
  });
}

function scheduleReconnect() {
  if (state.reconnectTimer) return;
  const delay = Math.min(1000 * 2 ** state.attempts, 10000);
  state.attempts += 1;
  state.reconnectTimer = setTimeout(() => {
    state.reconnectTimer = null;
    connect();
  }, delay);
}

function sendMessage() {
  const text = messageInput.value.trim();
  if (!text || !state.socket || state.socket.readyState !== WebSocket.OPEN) return;
  typingIndicator.textContent = "transmitting...";
  state.socket.send(text);
  messageInput.value = "";
  messageInput.focus();
  window.setTimeout(() => {
    if (typingIndicator.textContent === "transmitting...") {
      typingIndicator.textContent = "idle";
    }
  }, 500);
}

sendButton.addEventListener("click", sendMessage);
messageInput.addEventListener("keydown", (event) => {
  if (event.key === "Enter") {
    sendMessage();
    return;
  }
  typingIndicator.textContent = "typing...";
});
nameInput.addEventListener("keydown", (event) => {
  if (event.key === "Enter") connect();
});
messageInput.addEventListener("blur", () => {
  if (typingIndicator.textContent === "typing...") {
    typingIndicator.textContent = "idle";
  }
});

connect();

(() => {
  const panel = document.querySelector('[data-order-chat]');
  if (!panel) return;
  const status = panel.querySelector('[data-chat-status]');
  const messages = panel.querySelector('[data-chat-messages]');
  const form = panel.querySelector('[data-chat-form]');
  const send = panel.querySelector('[data-chat-send]');
  const input = form.elements.message;
  const seen = new Set();
  let socket;
  let reconnect;
  let stopped = false;

  function addMessage(message) {
    if (seen.has(message.id)) return;
    seen.add(message.id);
    const item = document.createElement('li');
    const author = document.createElement('strong');
    author.textContent = message.sender_name || 'Order participant';
    const body = document.createElement('p');
    body.textContent = message.body;
    const date = document.createElement('time');
    date.dateTime = message.created_at;
    date.textContent = new Date(message.created_at).toLocaleString();
    item.append(author, body, date);
    messages.append(item);
    messages.scrollTop = messages.scrollHeight;
  }

  function connect() {
    if (stopped) return;
    socket = new WebSocket(`${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}/orders/${panel.dataset.orderChat}/chat`);
    socket.addEventListener('open', () => {
      status.textContent = 'Connected';
      send.disabled = false;
    });
    socket.addEventListener('message', event => {
      let data;
      try { data = JSON.parse(event.data); } catch { return; }
      if (data.type === 'message' && data.message) addMessage(data.message);
      if (data.type === 'error') status.textContent = data.message;
      if (data.type === 'order_status') {
        status.textContent = `Order ${data.status}. Refresh the page to see the latest actions.`;
      }
    });
    socket.addEventListener('close', () => {
      send.disabled = true;
      status.textContent = 'Disconnected. Reconnecting…';
      if (!stopped) reconnect = setTimeout(connect, 5000);
    });
    socket.addEventListener('error', () => {
      status.textContent = 'The conversation is unavailable. Check your connection or sign in again.';
    });
  }

  form.addEventListener('submit', event => {
    event.preventDefault();
    const body = input.value.trim();
    if (!body || !socket || socket.readyState !== WebSocket.OPEN) return;
    const payload = JSON.stringify({body});
    if (new TextEncoder().encode(payload).length > 4096) {
      status.textContent = 'Please shorten your message.';
      return;
    }
    socket.send(payload);
    input.value = '';
  });
  addEventListener('pagehide', () => {
    stopped = true;
    clearTimeout(reconnect);
    if (socket) socket.close();
  });
  connect();
})();

Bun.serve({
  port: 3000,
  tls: {
    key: Bun.file("./server.key"),
    cert: Bun.file("./server.crt"),
  },
  fetch(req) {
    return new Response("BUNs");
  },
});

console.log("HTTPS сервер на https://localhost:3000");

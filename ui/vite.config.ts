import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import path from "path";

// The Go server's port (default 8080). Only a port is configurable, never a host,
// so the dev proxy can never point off loopback.
const PORT = process.env.CARDFIGHT_PORT ?? "8080";
if (!/^\d{1,5}$/.test(PORT)) throw new Error(`CARDFIGHT_PORT must be a port number, got "${PORT}"`);
const GO = `http://127.0.0.1:${PORT}`;
const GO_WS = `ws://127.0.0.1:${PORT}`;

// Proxies only what the UI calls. Never `/mcp`: that endpoint is unauthenticated
// and relies on loopback + the Host allowlist. `/ws` must NOT set changeOrigin:
// the server checks Origin host == Host, so the browser Host has to pass through.
export default defineConfig({
	plugins: [react()],
	resolve: { alias: { "@": path.resolve(__dirname, "./src") } },
	server: {
		host: "127.0.0.1",
		proxy: {
			"/api": { target: GO, changeOrigin: true },
			"/cards": { target: GO, changeOrigin: true },
			"/ws": { target: GO_WS, ws: true },
		},
	},
});

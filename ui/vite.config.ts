import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import path from "path";

const GO = "http://127.0.0.1:8080";
const GO_WS = "ws://127.0.0.1:8080";

// Proxies only what the UI calls. Never `/mcp`: that endpoint is unauthenticated
// and relies on loopback + the Host allowlist.
export default defineConfig({
	plugins: [react()],
	resolve: { alias: { "@": path.resolve(__dirname, "./src") } },
	server: {
		host: "127.0.0.1",
		proxy: {
			"/api": { target: GO, changeOrigin: true },
			"/cards": { target: GO, changeOrigin: true },
			"/ws": { target: GO_WS, ws: true, changeOrigin: true },
		},
	},
});

import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";

declare const process: { env: Record<string, string | undefined> };

const backend = "http://localhost:4330";

function devBaseURLPlaceholder(): Plugin {
    return {
        name: "dev-base-url-placeholder",
        apply: "serve",
        transformIndexHtml: {
            order: "pre",
            handler(html) {
                return html.replaceAll("__BASE_URL__", "http://localhost:5180");
            },
        },
    };
}

export default defineConfig({
    define: {
        __APP_VERSION__: JSON.stringify(process.env.VITE_APP_VERSION ?? "dev"),
    },
    plugins: [react(), devBaseURLPlaceholder()],
    server: {
        port: 5180,
        strictPort: true,
        proxy: {
            "/api/v1/ws": {
                target: backend,
                changeOrigin: true,
                ws: true,
            },
            "/api": {
                target: backend,
                changeOrigin: true,
            },
            "/uploads": {
                target: backend,
                changeOrigin: true,
            },
            "/robots.txt": {
                target: backend,
                changeOrigin: true,
            },
        },
    },
    build: {
        outDir: "../static",
        emptyOutDir: true,
        assetsInlineLimit: filePath => (/\.woff2?$/.test(filePath) ? false : undefined),
        rolldownOptions: {
            output: {
                codeSplitting: {
                    groups: [
                        {
                            name: "vendor-react",
                            test: /[\\/]node_modules[\\/](react|react-dom|react-router|scheduler)[\\/]/,
                        },
                    ],
                },
            },
        },
    },
});

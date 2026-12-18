import {defineConfig} from 'vite';
import solid from '@solidjs/vite-plugin';
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
    // Turnkey client mode: no index.html and no mount file — the plugin generates
    // the entries around src/App.tsx (wrapped in src/Document.tsx) and `vite build`
    // prerenders the shell into a purely static dist/client.
    plugins: [
        tailwindcss(),
        solid({start: true, diagnostics: true}), // add `ssr: true` for streaming SSR
    ],
    server: {
        port: 3000,
        proxy: {
            '/api': {
                target: 'http://localhost',
                changeOrigin: true,
            }
        }
    },
    build: {
        target: 'esnext',
        assetsInlineLimit: 0,
    },
});

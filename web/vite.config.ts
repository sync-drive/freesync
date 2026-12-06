import { fileURLToPath, URL } from "node:url"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig, searchForWorkspaceRoot } from "vite"

const branding = fileURLToPath(new URL("../assets/logos", import.meta.url))

export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    // HEIC and PDF previews load on demand. The minified HEIC decoder is about 3,225 kB.
    chunkSizeWarningLimit: 3300,
  },
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
      "@branding": branding,
    },
  },
  server: {
    fs: { allow: [searchForWorkspaceRoot(process.cwd()), branding] },
  },
})

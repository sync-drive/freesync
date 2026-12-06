import { fileURLToPath, URL } from "node:url"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig, searchForWorkspaceRoot } from "vite"

const branding = fileURLToPath(new URL("../assets/logos", import.meta.url))

export default defineConfig({
  plugins: [react(), tailwindcss()],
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

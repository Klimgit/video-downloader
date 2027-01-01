import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [
    {
      name: 'local-webview',
      transformIndexHtml(html) {
        return html.replace(/ crossorigin/g, '')
      },
    },
  ],
})

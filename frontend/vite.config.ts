import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, type Plugin } from 'vite'

// Vendor groups for long-term caching: app code changes every deploy, these rarely do. A group only
// holds the modules the app actually imports (tree-shaken), and a page chunk only pulls in the
// groups it uses, so /login and /track never download the maps library, cmdk, etc.
const pkg = (names: string) => new RegExp(`node_modules[\\/](?:[.]pnpm[\\/][^\\/]+[\\/]node_modules[\\/])?(?:${names})[\\/]`)

// The Geist font is only referenced from CSS (tokens.css), so the browser finds it after the stylesheet
// downloads. In a build, add a preload for its hashed file so it downloads in parallel with the CSS.
function preloadFont(): Plugin {
  return {
    name: 'raasta:preload-font',
    transformIndexHtml: {
      order: 'post',
      handler(_html, ctx) {
        const font = Object.keys(ctx.bundle ?? {}).find((f) => /Geist-Variable.*\.woff2$/.test(f))
        if (!font) return
        return [{ tag: 'link', attrs: { rel: 'preload', as: 'font', type: 'font/woff2', crossorigin: '', href: `/${font}` }, injectTo: 'head-prepend' }]
      },
    },
  }
}

// Service worker (public/sw.js is copied to dist as-is). After the build, write the precache list and a
// version into it. The list is the app shell: the entry chunk and its static imports, every chunk of the
// rider app (src/features/rider) with its static imports, the CSS those chunks import, and the font. Other
// pages (dispatcher, maps, cmdk) are cached on first use by the /assets/ cache-first rule, not precached.
// The version is a hash of the list (hashed file names change whenever their content does) plus the bytes
// of the unhashed public files in it.
function serviceWorker(): Plugin {
  let urls: string[] = []
  let version = ''
  let outDir = 'dist'
  let root = process.cwd()
  return {
    name: 'raasta:service-worker',
    apply: 'build',
    configResolved(cfg) {
      outDir = cfg.build.outDir
      root = cfg.root
    },
    generateBundle(_o, bundle) {
      const chunks = Object.values(bundle).filter((f) => f.type === 'chunk')
      const byName = new Map(chunks.map((c) => [c.fileName, c]))
      const keep = new Set<string>()
      const addChunk = (name: string) => {
        if (keep.has(name)) return
        const c = byName.get(name)
        if (!c) return
        keep.add(name)
        for (const css of c.viteMetadata?.importedCss ?? []) keep.add(css)
        for (const dep of c.imports) addChunk(dep)
      }
      for (const c of chunks) {
        const rider = (m: string) => /\/src\/features\/(?:rider|photos)\//.test(m.split(String.fromCharCode(92)).join('/'))
        if (c.isEntry || c.moduleIds.some(rider)) addChunk(c.fileName)
      }
      for (const f of Object.keys(bundle)) if (/Geist-Variable.*\.woff2$/.test(f)) keep.add(f)
      urls = [
        '/index.html',
        '/manifest.webmanifest',
        '/favicon.svg',
        '/icons/icon-192.png',
        '/icons/icon-512.png',
        ...[...keep].sort().map((f) => `/${f}`),
      ]
      // Unhashed public files (favicon, icons, manifest) keep their names when their content changes,
      // so their bytes go into the version too; otherwise a new icon would stay stuck in the old cache.
      const h = createHash('sha256').update(urls.join('\n'))
      for (const u of urls) if (!u.startsWith('/assets/') && u !== '/index.html') h.update(readFileSync(resolve(root, 'public', u.slice(1))))
      version = h.digest('hex').slice(0, 10)
    },
    closeBundle() {
      // Runs after the public folder was copied, so dist/sw.js exists.
      if (!urls.length) return
      const file = resolve(root, outDir, 'sw.js')
      const src = readFileSync(file, 'utf8')
      if (!src.includes('__SW_VERSION__') || !src.includes('/* __SW_PRECACHE__ */ []')) throw new Error('sw.js placeholders missing')
      writeFileSync(
        file,
        src.replace('__SW_VERSION__', version).replace('/* __SW_PRECACHE__ */ []', JSON.stringify(urls, null, 2)),
      )
    },
  }
}

// Dev: the Go API runs on :8080; proxying keeps the browser same-origin (no CORS).
const apiProxy = {
  '/api': { target: 'http://localhost:8080', changeOrigin: true },
  '/ws': { target: 'ws://localhost:8080', ws: true },
}

export default defineConfig({
  plugins: [react(), tailwindcss(), preloadFont(), serviceWorker()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  build: {
    rolldownOptions: {
      output: {
        codeSplitting: {
          // Each vendor group holds only its own package; shared tiny helpers stay where rolldown puts them.
          includeDependenciesRecursively: false,
          groups: [
            { name: 'vendor-react', test: pkg('react|react-dom|scheduler'), priority: 50 },
            { name: 'vendor-router', test: pkg('react-router|react-router-dom|@remix-run[\\/]router'), priority: 40 },
            { name: 'vendor-query', test: pkg('@tanstack[\\/]query-core|@tanstack[\\/]react-query'), priority: 40 },
            { name: 'vendor-maps', test: pkg('@vis[.]gl[\\/]react-google-maps|@googlemaps[\\/][^\\/]+|fast-deep-equal'), priority: 40 },
            { name: 'vendor-cmdk', test: pkg('cmdk'), priority: 40 },
            { name: 'vendor-sonner', test: pkg('sonner'), priority: 40 },
            { name: 'vendor-icons', test: pkg('lucide-react'), priority: 40 },
            { name: 'vendor-radix-core', test: pkg('@radix-ui[\\/](?:react-(?:slot|compose-refs|context|id|presence|portal|primitive|tooltip|popper|dismissable-layer|visually-hidden|arrow|use-[a-z-]+|direction)|primitive|rect)|radix-ui'), priority: 30 },
          ],
        },
      },
    },
  },
  server: { proxy: apiProxy },
  // `npm run build && npx vite preview` serves the production build (service worker on) against the local API.
  preview: { proxy: apiProxy },
})

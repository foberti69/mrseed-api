import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const DIST_DIR = path.join(__dirname, 'dist');
const PORT = Number(process.env.PORT || 5173);

const rawApi = (process.env.VITE_API_URL || process.env.API_URL || 'https://mrseed-api.onrender.com')
  .trim()
  .replace(/\/+$/, '');
const API_BASE = rawApi.startsWith('http') ? rawApi : `https://${rawApi}`;

const rawSite = (process.env.VITE_SITE_URL || process.env.RENDER_EXTERNAL_URL || 'https://mrseed-web.onrender.com')
  .trim()
  .replace(/\/+$/, '');
const SITE_URL = rawSite.startsWith('http') ? rawSite : `https://${rawSite}`;

const MIME_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.mjs': 'application/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.webp': 'image/webp',
  '.avif': 'image/avif',
  '.ico': 'image/x-icon',
  '.woff2': 'font/woff2',
  '.txt': 'text/plain; charset=utf-8',
};

const baseHtml = fs.readFileSync(path.join(DIST_DIR, 'index.html'), 'utf-8');

function escapeHtml(str = '') {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

function formatARS(amount) {
  return '$' + Math.round(Number(amount) || 0).toLocaleString('es-AR');
}

function injectMeta(html, { title, description, image, url }) {
  const safeTitle = escapeHtml(title);
  const safeDesc = escapeHtml(description);
  const safeImg = escapeHtml(image);
  const safeUrl = escapeHtml(url);

  return html
    .replace(/<title>[\s\S]*?<\/title>/i, `<title>${safeTitle}</title>`)
    .replace(
      /<meta\s+name="description"\s+content="[^"]*"\s*\/?>/i,
      `<meta name="description" content="${safeDesc}" />`
    )
    .replace(
      /<link\s+rel="canonical"\s+href="[^"]*"\s*\/?>/i,
      `<link rel="canonical" href="${safeUrl}" />`
    )
    .replace(
      /<meta\s+property="og:url"\s+content="[^"]*"\s*\/?>/i,
      `<meta property="og:url" content="${safeUrl}" />`
    )
    .replace(
      /<meta\s+property="og:title"\s+content="[^"]*"\s*\/?>/i,
      `<meta property="og:title" content="${safeTitle}" />`
    )
    .replace(
      /<meta\s+property="og:description"\s+content="[^"]*"\s*\/?>/i,
      `<meta property="og:description" content="${safeDesc}" />`
    )
    .replace(
      /<meta\s+property="og:image"\s+content="[^"]*"\s*\/?>/i,
      `<meta property="og:image" content="${safeImg}" />`
    )
    .replace(
      /<meta\s+property="og:image:secure_url"\s+content="[^"]*"\s*\/?>/i,
      `<meta property="og:image:secure_url" content="${safeImg}" />`
    )
    .replace(
      /<meta\s+property="og:image:alt"\s+content="[^"]*"\s*\/?>/i,
      `<meta property="og:image:alt" content="${safeTitle}" />`
    )
    .replace(
      /<meta\s+name="twitter:title"\s+content="[^"]*"\s*\/?>/i,
      `<meta name="twitter:title" content="${safeTitle}" />`
    )
    .replace(
      /<meta\s+name="twitter:description"\s+content="[^"]*"\s*\/?>/i,
      `<meta name="twitter:description" content="${safeDesc}" />`
    )
    .replace(
      /<meta\s+name="twitter:image"\s+content="[^"]*"\s*\/?>/i,
      `<meta name="twitter:image" content="${safeImg}" />`
    );
}

async function fetchJsonWithTimeout(url, timeoutMs = 3500) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const res = await fetch(url, { signal: controller.signal });
    if (!res.ok) return null;
    return await res.json();
  } catch {
    return null;
  } finally {
    clearTimeout(timer);
  }
}

async function buildHtmlForPath(pathname) {
  const fullUrl = `${SITE_URL}${pathname}`;

  // Dynamic OG preview for /producto/:slug
  const prodMatch = pathname.match(/^\/producto\/([^/]+)\/?$/);
  if (prodMatch) {
    const slug = decodeURIComponent(prodMatch[1]);
    const data = await fetchJsonWithTimeout(`${API_BASE}/api/products/${encodeURIComponent(slug)}`);
    if (data?.product) {
      const p = data.product;
      const bankName = data.bank?.name || p.bank_name || p.brand || 'MrSeed';
      const firstVar = Array.isArray(p.variants) && p.variants.length > 0 ? p.variants[0] : null;
      const priceText = firstVar
        ? `${formatARS(firstVar.price_cash)} ARS (20% OFF Transf.)`
        : '';
      const ts = p.tech_sheet;
      const parts = [
        priceText,
        p.subcategory,
        ts?.thc_max ? `THC ${ts.thc_max}%` : '',
        ts?.flowering_weeks || '',
        p.short_description,
      ].filter(Boolean);

      return injectMeta(baseHtml, {
        title: `${p.name} — ${bankName} | MrSeed`,
        description: parts.join(' · ').slice(0, 220),
        image: p.main_image_url || `${SITE_URL}/og-preview.jpg`,
        url: fullUrl,
      });
    }
  }

  // Dynamic OG preview for /banco/:slug
  const bankMatch = pathname.match(/^\/banco\/([^/]+)\/?$/);
  if (bankMatch) {
    const slug = decodeURIComponent(bankMatch[1]);
    const data = await fetchJsonWithTimeout(`${API_BASE}/api/banks/${encodeURIComponent(slug)}`);
    if (data?.bank) {
      const b = data.bank;
      return injectMeta(baseHtml, {
        title: `${b.name} — Catálogo Oficial | MrSeed`,
        description:
          b.description ||
          `Genéticas oficiales de ${b.name} (${b.country}) con 20% OFF por transferencia y envíos discretos.`,
        image: b.logo_url || `${SITE_URL}/og-preview.jpg`,
        url: fullUrl,
      });
    }
  }

  return baseHtml;
}

const server = http.createServer(async (req, res) => {
  try {
    const urlObj = new URL(req.url || '/', `http://${req.headers.host || 'localhost'}`);
    const pathname = decodeURIComponent(urlObj.pathname);

    // Health check for Render Web Service
    if (pathname === '/healthz') {
      res.writeHead(200, { 'Content-Type': 'text/plain' });
      res.end('ok');
      return;
    }

    // Serve static files from dist/
    const safePath = path.normalize(pathname).replace(/^(\.\.[/\\])+/, '');
    const filePath = path.join(DIST_DIR, safePath);
    if (safePath !== '/' && safePath !== '\\' && fs.existsSync(filePath) && fs.statSync(filePath).isFile()) {
      const ext = path.extname(filePath).toLowerCase();
      const cacheControl = pathname.startsWith('/assets/')
        ? 'public, max-age=31536000, immutable'
        : 'public, max-age=3600';
      res.writeHead(200, {
        'Content-Type': MIME_TYPES[ext] || 'application/octet-stream',
        'Cache-Control': cacheControl,
      });
      fs.createReadStream(filePath).pipe(res);
      return;
    }

    // Serve SPA HTML with dynamic Open Graph meta tags
    const html = await buildHtmlForPath(pathname);
    res.writeHead(200, {
      'Content-Type': 'text/html; charset=utf-8',
      'Cache-Control': 'public, max-age=60',
    });
    res.end(html);
  } catch (err) {
    res.writeHead(500, { 'Content-Type': 'text/plain' });
    res.end('Internal server error');
  }
});

server.listen(PORT, () => {
  console.log(`MrSeed Web Server listening on :${PORT} (API: ${API_BASE}, SITE: ${SITE_URL})`);
});

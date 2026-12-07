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

function normalizeOgImage(imgUrl, fallback) {
  if (!imgUrl) return fallback;
  // Ensure Unsplash serves exact 1200x630 JPEG (WhatsApp rejects WebP/AVIF or mismatched og:image:width/height)
  if (imgUrl.includes('images.unsplash.com')) {
    const base = imgUrl.split('?')[0];
    return `${base}?fm=jpg&fit=crop&w=1200&h=630&q=80`;
  }
  return imgUrl;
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
      /<link\s+rel="image_src"\s+href="[^"]*"\s*\/?>/i,
      `<link rel="image_src" href="${safeImg}" />`
    )
    .replace(
      /<meta\s+itemprop="image"\s+content="[^"]*"\s*\/?>/i,
      `<meta itemprop="image" content="${safeImg}" />`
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

async function fetchWithTimeout(url, asJson = true, timeoutMs = 8000) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const res = await fetch(url, { signal: controller.signal });
    if (!res.ok) return null;
    return asJson ? await res.json() : await res.text();
  } catch {
    return null;
  } finally {
    clearTimeout(timer);
  }
}

export default async function handler(req, res) {
  const proto = req.headers['x-forwarded-proto'] || 'https';
  const host = req.headers['x-forwarded-host'] || req.headers.host || 'localhost';
  const siteUrl = `${proto}://${host}`;

  const rawApi = (process.env.VITE_API_URL || process.env.API_URL || 'https://mrseed-api.onrender.com')
    .trim()
    .replace(/\/+$/, '');
  const apiBase = rawApi.startsWith('http') ? rawApi : `https://${rawApi}`;

  const type = String(req.query.type || '');
  const slug = String(req.query.slug || '');

  const apiUrl =
    type === 'producto' && slug
      ? `${apiBase}/api/products/${encodeURIComponent(slug)}`
      : type === 'banco' && slug
        ? `${apiBase}/api/banks/${encodeURIComponent(slug)}`
        : null;

  const [baseHtml, data] = await Promise.all([
    fetchWithTimeout(`${siteUrl}/index.html`, false, 5000),
    apiUrl ? fetchWithTimeout(apiUrl, true, 8000) : Promise.resolve(null),
  ]);

  if (!baseHtml) {
    // Fallback minimal HTML with valid OG tags so WhatsApp/crawlers never get a broken 302 loop
    const fallbackTitle = data?.product
      ? `${data.product.name} — ${data.bank?.name || data.product.brand || 'MrSeed'} | MrSeed`
      : 'MrSeed — Genéticas Certificadas INASE & Cultivo Indoor';
    const fallbackDesc =
      data?.product?.short_description ||
      'Bancos nacionales e importados con trazabilidad INASE, fichas técnicas completas y 20% OFF por transferencia.';
    const fallbackImg = data?.product?.main_image_url || `${siteUrl}/og-preview.jpg`;
    res.setHeader('Content-Type', 'text/html; charset=utf-8');
    return res.status(200).send(`<!DOCTYPE html><html lang="es-AR"><head>
<meta charset="UTF-8" />
<title>${escapeHtml(fallbackTitle)}</title>
<meta property="og:type" content="website" />
<meta property="og:site_name" content="MrSeed Argentina" />
<meta property="og:title" content="${escapeHtml(fallbackTitle)}" />
<meta property="og:description" content="${escapeHtml(fallbackDesc)}" />
<meta property="og:image" content="${escapeHtml(fallbackImg)}" />
<meta property="og:image:width" content="1200" />
<meta property="og:image:height" content="630" />
<meta name="twitter:card" content="summary_large_image" />
<meta http-equiv="refresh" content="0;url=/" />
</head><body></body></html>`);
  }

  let html = baseHtml;

  if (type === 'producto' && data?.product) {
    const p = data.product;
    const bankName = data.bank?.name || p.bank_name || p.brand || 'MrSeed';
    const firstVar = Array.isArray(p.variants) && p.variants.length > 0 ? p.variants[0] : null;
    const priceText = firstVar ? `${formatARS(firstVar.price_cash)} ARS (20% OFF Transf.)` : '';
    const ts = p.tech_sheet;
    const parts = [
      priceText,
      p.subcategory,
      ts?.thc_max ? `THC ${ts.thc_max}%` : '',
      ts?.flowering_weeks || '',
      p.short_description,
    ].filter(Boolean);

    html = injectMeta(baseHtml, {
      title: `${p.name} — ${bankName} | MrSeed`,
      description: parts.join(' · ').slice(0, 220),
      image: normalizeOgImage(p.main_image_url, `${siteUrl}/og-preview.jpg`),
      url: `${siteUrl}/producto/${encodeURIComponent(slug)}`,
    });
  } else if (type === 'banco' && data?.bank) {
    const b = data.bank;
    html = injectMeta(baseHtml, {
      title: `${b.name} — Catálogo Oficial | MrSeed`,
      description:
        b.description ||
        `Genéticas oficiales de ${b.name} (${b.country}) con 20% OFF por transferencia y envíos discretos.`,
      image: normalizeOgImage(b.logo_url, `${siteUrl}/og-preview.jpg`),
      url: `${siteUrl}/banco/${encodeURIComponent(slug)}`,
    });
  }

  res.setHeader('Content-Type', 'text/html; charset=utf-8');
  res.setHeader('Cache-Control', 'public, s-maxage=60, stale-while-revalidate=300');
  res.status(200).send(html);
}

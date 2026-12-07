import React, { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api, FALLBACK_IMG, formatARS, seedTypeLabel } from '../api';
import { useCart } from '../context/CartContext';
import type { Bank, Product } from '../types';

export function ProductDetailPage() {
  const { slug } = useParams<{ slug: string }>();
  const { addItem } = useCart();
  const [bank, setBank] = useState<Bank | null>(null);
  const [product, setProduct] = useState<Product | null>(null);
  const [crossSell, setCrossSell] = useState<Product[]>([]);
  const [selectedVarIdx, setSelectedVarIdx] = useState(0);
  const [activePhoto, setActivePhoto] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [copiedShare, setCopiedShare] = useState(false);

  useEffect(() => {
    if (!slug) return;
    setLoading(true);
    setError('');
    api
      .getProductDetail(slug)
      .then((res) => {
        setBank(res.bank || null);
        setProduct(res.product);
        setCrossSell(res.cross_sell || []);
        setActivePhoto(res.product.main_image_url || FALLBACK_IMG);
        const defIdx = res.product.variants.findIndex((v) => v.presentation.includes('x4'));
        setSelectedVarIdx(defIdx >= 0 ? defIdx : 0);
        document.title = `${res.product.name} — ${res.bank?.name || res.product.brand} | MrSeed`;
      })
      .catch((err) => setError(err instanceof Error ? err.message : 'Producto no encontrado'))
      .finally(() => setLoading(false));
    return () => {
      document.title = 'MrSeed — Genéticas Certificadas INASE & Cultivo Indoor';
    };
  }, [slug]);

  const handleShare = async () => {
    const shareUrl = window.location.href;
    const shareTitle = product ? `${product.name} — ${bank?.name || product.brand} | MrSeed` : 'MrSeed';
    if (navigator.share) {
      try {
        await navigator.share({ title: shareTitle, url: shareUrl });
        return;
      } catch {
        // user cancelled
      }
    }
    try {
      await navigator.clipboard.writeText(shareUrl);
      setCopiedShare(true);
      setTimeout(() => setCopiedShare(false), 2200);
    } catch {
      // ignore clipboard errors
    }
  };

  if (loading) {
    return (
      <main className="flex-1 max-w-7xl w-full mx-auto px-6 py-12">
        <div className="h-[520px] rounded-lg bg-surface-card border border-outline-subtle animate-pulse" />
      </main>
    );
  }

  if (error || !product) {
    return (
      <main className="flex-1 max-w-7xl w-full mx-auto px-6 py-16 text-center">
        <h1 className="font-headline text-headline-md text-on-surface mb-2">Producto no encontrado</h1>
        <p className="text-body-md text-on-surface-muted mb-6">{error}</p>
        <Link to="/catalogo" className="bg-primary text-on-primary px-5 py-2.5 rounded font-label text-label-lg">
          Explorar catálogo
        </Link>
      </main>
    );
  }

  const activeVariant = product.variants[selectedVarIdx] || product.variants[0];
  const gallery =
    product.gallery_urls && product.gallery_urls.length > 0
      ? product.gallery_urls
      : [product.main_image_url || FALLBACK_IMG];
  const ts = product.tech_sheet;
  const sp = product.supply_sheet;

  return (
    <main className="flex-1 max-w-7xl w-full mx-auto px-6 py-8 flex flex-col gap-12">
      {/* Breadcrumb */}
      <nav aria-label="Ruta de navegación" className="flex flex-wrap items-center gap-2 text-body-sm text-on-surface-muted">
        <Link to="/" className="hover:text-primary">
          Inicio
        </Link>
        <span aria-hidden="true">&gt;</span>
        {bank ? (
          <>
            <Link
              to={`/catalogo?category=semillas&origin_type=${bank.origin_type}`}
              className="hover:text-primary"
            >
              {bank.origin_type === 'nacional' ? 'Bancos Nacionales' : 'Bancos Importados'}
            </Link>
            <span aria-hidden="true">&gt;</span>
            <Link to={`/banco/${bank.slug}`} className="hover:text-primary">
              {bank.name}
            </Link>
          </>
        ) : (
          <Link to={`/categoria/${product.category}`} className="hover:text-primary capitalize">
            {product.category}
          </Link>
        )}
        <span aria-hidden="true">&gt;</span>
        <span className="text-on-surface text-label-md">{product.name}</span>
      </nav>

      {/* Two-Column Main Layout */}
      <section
        aria-label={`Ficha técnica y compra de ${product.name}`}
        className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start"
      >
        {/* Left Column: Visual & E-commerce */}
        <div className="lg:col-span-5 flex flex-col gap-6">
          <div className="bg-surface-card rounded-lg border border-outline-subtle p-4 shadow-botanical flex flex-col gap-4">
            <div className="relative rounded-md overflow-hidden bg-surface-sage">
              <img
                src={activePhoto || FALLBACK_IMG}
                alt={product.name}
                width={600}
                height={600}
                fetchPriority="high"
                onError={(e) => {
                  e.currentTarget.src = FALLBACK_IMG;
                }}
                className="w-full aspect-square object-cover"
              />
              {ts?.inase_code && (
                <span className="absolute top-3 left-3 inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-secondary-container text-on-secondary-container text-label-md font-label shadow-sm">
                  <span className="material-symbols-outlined text-[15px]" aria-hidden="true">
                    qr_code_2
                  </span>
                  Trazabilidad INASE
                </span>
              )}
            </div>

            {gallery.length > 1 && (
              <div className="grid grid-cols-3 gap-3">
                {gallery.slice(0, 3).map((url, idx) => (
                  <button
                    key={idx}
                    type="button"
                    onClick={() => setActivePhoto(url)}
                    className={`rounded-md overflow-hidden focus-visible:outline-none ${
                      activePhoto === url
                        ? 'border-2 border-primary'
                        : 'border border-outline-subtle hover:border-primary'
                    }`}
                  >
                    <img
                      src={url}
                      alt={`Vista ${idx + 1} de ${product.name}`}
                      width={160}
                      height={100}
                      onError={(e) => {
                        e.currentTarget.src = FALLBACK_IMG;
                      }}
                      className="w-full h-20 object-cover bg-surface-sage"
                    />
                  </button>
                ))}
              </div>
            )}
          </div>

          {/* Pack Size Selector & Pricing Block */}
          {activeVariant && (
            <div className="bg-surface-card rounded-lg border border-outline-subtle p-6 shadow-botanical flex flex-col gap-5">
              <div className="flex flex-col gap-2.5">
                <span className="text-label-md text-on-surface-muted uppercase tracking-wide">
                  Presentación oficial
                </span>
                <div
                  className="grid grid-cols-2 sm:grid-cols-4 gap-2"
                  role="group"
                  aria-label="Seleccionar presentación"
                >
                  {product.variants.map((v, idx) => (
                    <button
                      key={v.id}
                      type="button"
                      aria-pressed={selectedVarIdx === idx}
                      onClick={() => setSelectedVarIdx(idx)}
                      className={`py-2.5 px-3 rounded text-label-md font-label transition-colors duration-state-change ${
                        selectedVarIdx === idx
                          ? 'bg-primary text-on-primary'
                          : 'bg-surface-sage text-on-surface hover:bg-primary-container'
                      }`}
                    >
                      {v.presentation}
                    </button>
                  ))}
                </div>
              </div>

              <div className="bg-surface-sage rounded-md p-4 flex flex-col gap-1.5 tabular-nums">
                <div className="flex items-center justify-between gap-2">
                  <span className="text-body-sm text-on-surface-muted">Precio de Lista</span>
                  <span className="text-body-md text-on-surface-muted line-through">
                    {formatARS(activeVariant.price_list)} ARS
                  </span>
                </div>
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <span className="text-label-lg text-on-surface font-label">
                      Transferencia / Efectivo
                    </span>
                    <span className="px-2.5 py-0.5 rounded-full bg-tertiary-container text-on-tertiary-container text-label-sm font-label">
                      20% OFF
                    </span>
                  </div>
                  <span className="font-headline text-headline-md text-primary">
                    {formatARS(activeVariant.price_cash)} ARS
                  </span>
                </div>
              </div>

              <button
                type="button"
                disabled={activeVariant.stock <= 0}
                onClick={() => addItem(product, activeVariant, 1)}
                className="w-full inline-flex items-center justify-center gap-2 bg-primary text-on-primary px-6 py-3.5 rounded font-label text-label-lg transition-colors duration-state-change hover:bg-primary-hover disabled:opacity-50"
              >
                <span className="material-symbols-outlined text-[20px]" aria-hidden="true">
                  add_shopping_cart
                </span>
                <span>{activeVariant.stock > 0 ? 'Agregar al Carrito' : 'Sin Stock'}</span>
              </button>

              <div className="flex items-center justify-center gap-2 text-body-sm text-on-surface">
                <span
                  className={`inline-block w-2.5 h-2.5 rounded-full ${
                    activeVariant.stock > 5
                      ? 'bg-secondary'
                      : activeVariant.stock > 0
                        ? 'bg-warning'
                        : 'bg-error'
                  }`}
                  aria-hidden="true"
                />
                <span>
                  {activeVariant.stock > 5
                    ? `En stock (${activeVariant.stock} u.) — Envío discreto a todo el país`
                    : activeVariant.stock > 0
                      ? `Últimas ${activeVariant.stock} unidades disponibles`
                      : 'Agotado temporalmente'}
                </span>
              </div>
            </div>
          )}
        </div>

        {/* Right Column: Plant or Supply Technical Sheet */}
        <div className="lg:col-span-7 bg-surface-card rounded-lg border border-outline-subtle p-6 lg:p-8 shadow-botanical flex flex-col gap-7">
          <div className="flex flex-col gap-3 border-b border-outline-subtle pb-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              {bank ? (
                <Link
                  to={`/banco/${bank.slug}`}
                  className="inline-flex items-center gap-1.5 text-label-lg text-primary hover:underline font-label"
                >
                  <span>{bank.name}</span>
                  <span className="material-symbols-outlined text-[16px]" aria-hidden="true">
                    open_in_new
                  </span>
                </Link>
              ) : (
                <span className="text-label-lg text-primary font-label">{product.brand}</span>
              )}

              {ts?.inase_code ? (
                <span
                  role="status"
                  className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-secondary-container text-on-secondary-container text-label-md font-label"
                >
                  <span className="material-symbols-outlined text-[15px]" aria-hidden="true">
                    verified
                  </span>
                  Registro INASE Verificado
                </span>
              ) : sp?.is_organic ? (
                <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-secondary-container text-on-secondary-container text-label-md font-label">
                  <span className="material-symbols-outlined text-[15px]" aria-hidden="true">
                    eco
                  </span>
                  Apto Cultivo Orgánico
                </span>
              ) : null}
            </div>
            <div className="flex items-start justify-between gap-3">
              <h1 className="font-display text-display-lg-mobile lg:text-display-lg text-on-surface">
                {product.name}
              </h1>
              <button
                type="button"
                onClick={handleShare}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-surface-sage hover:bg-primary-container text-primary text-label-md font-label shrink-0 transition-colors"
              >
                <span className="material-symbols-outlined text-[16px]" aria-hidden="true">
                  {copiedShare ? 'check' : 'share'}
                </span>
                <span>{copiedShare ? 'Copiado' : 'Compartir'}</span>
              </button>
            </div>
            {product.short_description && (
              <p className="text-body-md text-on-surface-muted">{product.short_description}</p>
            )}
          </div>

          {ts ? (
            <>
              {/* Genetic Ratio Bar */}
              <div className="flex flex-col gap-2.5">
                <div className="flex items-center justify-between text-label-md font-label tabular-nums">
                  <span className="text-primary">{ts.sativa_pct}% Sativa</span>
                  <span className="text-on-secondary-container">{ts.indica_pct}% Índica</span>
                </div>
                <div
                  className="w-full h-3 rounded-full overflow-hidden flex bg-surface-sage"
                  role="img"
                  aria-label={`Proporción genética ${ts.sativa_pct}% Sativa y ${ts.indica_pct}% Índica`}
                >
                  <div className="h-full bg-primary" style={{ width: `${ts.sativa_pct}%` }} />
                  <div className="h-full bg-secondary" style={{ width: `${ts.indica_pct}%` }} />
                </div>
              </div>

              {/* Structured Agronomic Table */}
              <div className="bg-surface-sage rounded-md p-5 flex flex-col gap-3">
                <h2 className="font-headline text-headline-sm text-on-surface mb-1">
                  Especificaciones Agronómicas
                </h2>
                <dl className="divide-y divide-outline-subtle">
                  {[
                    { icon: 'account_tree', label: 'Linaje', value: ts.lineage },
                    { icon: 'psychiatry', label: 'Tipo', value: seedTypeLabel(ts.seed_type) },
                    {
                      icon: 'science',
                      label: 'THC',
                      value:
                        ts.thc_min && ts.thc_min !== ts.thc_max
                          ? `${ts.thc_min}% - ${ts.thc_max}%`
                          : `${ts.thc_max}%`,
                      highlight: true,
                    },
                    {
                      icon: 'biotech',
                      label: 'CBD',
                      value: ts.cbd_pct < 0.5 ? `< ${ts.cbd_pct}%` : `${ts.cbd_pct}%`,
                    },
                    { icon: 'wb_incandescent', label: 'Floración Indoor', value: ts.flowering_weeks },
                    {
                      icon: 'sunny',
                      label: 'Cosecha Exterior (Hemisferio Sur)',
                      value: ts.harvest_outdoor_sh,
                    },
                    { icon: 'inventory_2', label: 'Producción Indoor', value: ts.yield_indoor },
                    { icon: 'park', label: 'Producción Exterior', value: ts.yield_outdoor },
                    {
                      icon: 'potted_plant',
                      label: 'Maceta Sugerida',
                      value: `${ts.recommended_pot_l} Litros`,
                    },
                  ].map((row) => (
                    <div
                      key={row.label}
                      className="py-2.5 flex items-center justify-between gap-4 tabular-nums"
                    >
                      <dt className="flex items-center gap-2.5 text-body-md text-on-surface-muted">
                        <span
                          className="material-symbols-outlined text-primary text-[18px]"
                          aria-hidden="true"
                        >
                          {row.icon}
                        </span>
                        <span>{row.label}</span>
                      </dt>
                      <dd
                        className={`text-label-lg text-right ${
                          row.highlight ? 'text-primary' : 'text-on-surface'
                        }`}
                      >
                        {row.value || '—'}
                      </dd>
                    </div>
                  ))}
                </dl>
              </div>

              {/* Organoleptic & Effects */}
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="flex flex-col gap-4">
                  {ts.terpenes.length > 0 && (
                    <div className="flex flex-col gap-2">
                      <h3 className="font-headline text-title-md text-on-surface">
                        Terpenos Dominantes
                      </h3>
                      <div className="flex flex-wrap gap-2">
                        {ts.terpenes.map((t) => (
                          <span
                            key={t}
                            className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-surface-sage text-on-surface text-label-md font-label"
                          >
                            <span
                              className="material-symbols-outlined text-primary text-[15px]"
                              aria-hidden="true"
                            >
                              science
                            </span>
                            {t}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}

                  {ts.flavors.length > 0 && (
                    <div className="flex flex-col gap-2">
                      <h3 className="font-headline text-title-md text-on-surface">
                        Perfil de Sabores
                      </h3>
                      <div className="flex flex-wrap gap-2">
                        {ts.flavors.map((f) => (
                          <span
                            key={f}
                            className="px-3 py-1 rounded-full border border-outline-subtle bg-surface-card text-on-surface text-label-md font-label"
                          >
                            {f}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}
                </div>

                {Object.keys(ts.effects).length > 0 && (
                  <div className="flex flex-col gap-3">
                    <h3 className="font-headline text-title-md text-on-surface">
                      Efectos Reportados
                    </h3>
                    <div className="flex flex-col gap-3">
                      {Object.entries(ts.effects).map(([eff, pct], idx) => (
                        <div key={eff} className="flex flex-col gap-1.5">
                          <div className="flex items-center justify-between text-label-md font-label tabular-nums">
                            <span className="text-on-surface capitalize">{eff}</span>
                            <span className={idx % 2 === 0 ? 'text-primary' : 'text-on-secondary-container'}>
                              {pct}%
                            </span>
                          </div>
                          <div className="w-full h-2.5 rounded-full bg-surface-sage overflow-hidden">
                            <div
                              className={`h-full rounded-full ${
                                idx % 2 === 0 ? 'bg-primary' : 'bg-secondary'
                              }`}
                              style={{ width: `${Math.min(100, Math.max(0, pct))}%` }}
                            />
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            </>
          ) : sp ? (
            <div className="bg-surface-sage rounded-md p-5 flex flex-col gap-4">
              <h2 className="font-headline text-headline-sm text-on-surface">
                Ficha Técnica del Insumo
              </h2>
              <dl className="divide-y divide-outline-subtle">
                <div className="py-2.5 flex justify-between gap-4">
                  <dt className="text-body-md text-on-surface-muted">Etapa recomendada</dt>
                  <dd className="text-label-lg text-on-surface capitalize">
                    {sp.stage.replace('_', ' ')}
                  </dd>
                </div>
                <div className="py-2.5 flex justify-between gap-4">
                  <dt className="text-body-md text-on-surface-muted">Composición</dt>
                  <dd className="text-label-lg text-on-surface text-right max-w-md">
                    {sp.composition}
                  </dd>
                </div>
                {Object.entries(sp.specs_json || {}).map(([k, v]) => (
                  <div key={k} className="py-2.5 flex justify-between gap-4 tabular-nums">
                    <dt className="text-body-md text-on-surface-muted">{k}</dt>
                    <dd className="text-label-lg text-primary">{v}</dd>
                  </div>
                ))}
              </dl>
            </div>
          ) : null}
        </div>
      </section>

      {/* Bottom Section: Completa tu cultivo */}
      {crossSell.length > 0 && (
        <section aria-labelledby="cross-sell-heading" className="flex flex-col gap-5">
          <div className="flex flex-col sm:flex-row sm:items-baseline justify-between gap-2">
            <h2 id="cross-sell-heading" className="font-headline text-headline-md text-on-surface">
              Completa tu cultivo
            </h2>
            <span className="text-body-md text-on-surface-muted">
              Recomendados para {product.name}
            </span>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-6 items-stretch">
            {crossSell.map((cs) => {
              const v = cs.variants[0];
              return (
                <article
                  key={cs.id}
                  className="bg-surface-card rounded-lg border border-outline-subtle p-5 shadow-botanical flex items-center gap-4"
                >
                  <Link to={`/producto/${cs.slug}`} className="shrink-0">
                    <img
                      src={cs.main_image_url || FALLBACK_IMG}
                      alt={cs.name}
                      width={96}
                      height={96}
                      loading="lazy"
                      onError={(e) => {
                        e.currentTarget.src = FALLBACK_IMG;
                      }}
                      className="w-24 h-24 rounded-md object-cover bg-surface-sage"
                    />
                  </Link>
                  <div className="flex flex-col gap-1.5 flex-1 min-w-0">
                    <span className="text-label-sm text-primary font-label truncate">
                      {cs.subcategory}
                    </span>
                    <Link to={`/producto/${cs.slug}`} className="hover:text-primary">
                      <h3 className="font-headline text-title-md text-on-surface truncate">
                        {cs.name}
                      </h3>
                    </Link>
                    {v && (
                      <>
                        <span className="font-headline text-title-md text-primary tabular-nums">
                          {formatARS(v.price_cash)} ARS
                        </span>
                        <button
                          type="button"
                          onClick={() => addItem(cs, v, 1)}
                          className="mt-1 inline-flex items-center justify-center bg-surface-sage text-primary hover:bg-primary-container px-3 py-1.5 rounded text-label-md font-label transition-colors"
                        >
                          Agregar
                        </button>
                      </>
                    )}
                  </div>
                </article>
              );
            })}
          </div>
        </section>
      )}
    </main>
  );
}

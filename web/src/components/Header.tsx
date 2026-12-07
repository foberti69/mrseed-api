import React, { useEffect, useRef, useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { api, FALLBACK_IMG, formatARS } from '../api';
import { useCart } from '../context/CartContext';
import type { Bank, Product } from '../types';

export function Header() {
  const { totalCount, openCart } = useCart();
  const [banks, setBanks] = useState<Bank[]>([]);
  const [openMenu, setOpenMenu] = useState<'nacional' | 'importado' | null>(null);
  const [query, setQuery] = useState('');
  const [suggestions, setSuggestions] = useState<Product[]>([]);
  const [showSuggestions, setShowSuggestions] = useState(false);
  const headerRef = useRef<HTMLElement>(null);
  const navigate = useNavigate();
  const location = useLocation();

  useEffect(() => {
    api.getBanks().then(setBanks).catch(() => {});
  }, []);

  // Close menus on route change
  useEffect(() => {
    setOpenMenu(null);
    setShowSuggestions(false);
  }, [location.pathname, location.search]);

  // Close on Escape or outside click
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpenMenu(null);
        setShowSuggestions(false);
      }
    };
    const onClickOutside = (e: MouseEvent) => {
      if (headerRef.current && !headerRef.current.contains(e.target as Node)) {
        setOpenMenu(null);
        setShowSuggestions(false);
      }
    };
    document.addEventListener('keydown', onKey);
    document.addEventListener('mousedown', onClickOutside);
    return () => {
      document.removeEventListener('keydown', onKey);
      document.removeEventListener('mousedown', onClickOutside);
    };
  }, []);

  // Live predictive search
  useEffect(() => {
    const trimmed = query.trim();
    if (trimmed.length < 2) {
      setSuggestions([]);
      return;
    }
    const timer = setTimeout(() => {
      api
        .getProducts({ q: trimmed })
        .then((res) => setSuggestions(res.slice(0, 5)))
        .catch(() => setSuggestions([]));
    }, 180);
    return () => clearTimeout(timer);
  }, [query]);

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setShowSuggestions(false);
    const trimmed = query.trim();
    navigate(trimmed ? `/catalogo?q=${encodeURIComponent(trimmed)}` : '/catalogo');
  };

  const nationalBanks = banks.filter((b) => b.origin_type === 'nacional');
  const importedBanks = banks.filter((b) => b.origin_type === 'importado');
  const activeMenuBanks = openMenu === 'nacional' ? nationalBanks : importedBanks;
  const totalMenuGenetics = activeMenuBanks.reduce((acc, b) => acc + (b.product_count || 0), 0);

  return (
    <header ref={headerRef} className="sticky top-0 z-40 bg-surface-card border-b border-outline-subtle">
      <div className="max-w-7xl mx-auto px-6 py-3.5 flex items-center justify-between gap-6">
        {/* Brand Logo */}
        <Link
          to="/"
          className="flex items-center gap-2.5 shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary rounded-sm"
        >
          <span className="w-9 h-9 rounded bg-primary text-on-primary flex items-center justify-center">
            <span className="material-symbols-outlined text-[22px]" aria-hidden="true">
              spa
            </span>
          </span>
          <span className="font-headline text-headline-md text-on-surface tracking-tight">MrSeed</span>
        </Link>

        {/* Predictive Search Bar */}
        <search className="flex-1 max-w-xl hidden md:block relative">
          <form
            onSubmit={handleSearchSubmit}
            className="relative flex items-center w-full bg-surface-sage border border-outline-subtle rounded px-4 py-2 focus-within:border-primary focus-within:bg-surface-card transition-colors duration-state-change ease-state-change"
          >
            <input
              type="search"
              value={query}
              onFocus={() => setShowSuggestions(true)}
              onChange={(e) => {
                setQuery(e.target.value);
                setShowSuggestions(true);
              }}
              aria-label="Buscar genéticas, sustratos, fertilizantes"
              placeholder="Buscar genéticas, sustratos, fertilizantes..."
              className="w-full bg-transparent border-0 p-0 text-body-md text-on-surface placeholder:text-on-surface-muted focus:outline-none focus:ring-0"
            />
            <button
              type="submit"
              aria-label="Buscar"
              className="ml-2 text-primary hover:opacity-80 flex items-center justify-center"
            >
              <span className="material-symbols-outlined text-[20px]" aria-hidden="true">
                search
              </span>
            </button>
          </form>

          {showSuggestions && suggestions.length > 0 && (
            <div className="absolute left-0 right-0 top-full mt-2 bg-surface-card border border-outline-subtle rounded-lg shadow-elevated overflow-hidden z-50">
              <ul className="divide-y divide-outline-subtle">
                {suggestions.map((item) => {
                  const firstVar = item.variants[0];
                  return (
                    <li key={item.id}>
                      <Link
                        to={`/producto/${item.slug}`}
                        className="flex items-center gap-3 p-3 hover:bg-surface-sage transition-colors"
                      >
                        <img
                          src={item.main_image_url || FALLBACK_IMG}
                          alt=""
                          width={44}
                          height={44}
                          onError={(e) => {
                            e.currentTarget.src = FALLBACK_IMG;
                          }}
                          className="w-11 h-11 rounded object-cover shrink-0 bg-surface-sage"
                        />
                        <div className="flex-1 min-w-0">
                          <p className="font-headline text-title-md text-on-surface truncate">{item.name}</p>
                          <p className="text-body-sm text-on-surface-muted truncate">
                            {item.bank_name || item.brand} · {item.subcategory}
                          </p>
                        </div>
                        {firstVar && (
                          <span className="font-headline text-label-lg text-primary tabular-nums shrink-0">
                            {formatARS(firstVar.price_cash)}
                          </span>
                        )}
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </div>
          )}
        </search>

        {/* Cart Action */}
        <div className="flex items-center gap-3 shrink-0">
          <button
            type="button"
            onClick={openCart}
            aria-label={`Carrito de compras con ${totalCount} artículos`}
            className="relative inline-flex items-center justify-center w-10 h-10 rounded bg-surface-sage text-on-surface transition-colors duration-state-change ease-state-change hover:bg-primary-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
          >
            <span className="material-symbols-outlined text-[20px]" aria-hidden="true">
              shopping_bag
            </span>
            {totalCount > 0 && (
              <span
                aria-hidden="true"
                className="absolute -top-1.5 -right-1.5 inline-flex items-center justify-center min-w-[20px] h-[20px] px-1 rounded-full bg-primary text-on-primary tabular-nums text-label-sm"
              >
                {totalCount}
              </span>
            )}
          </button>
        </div>
      </div>

      {/* Main Navigation Bar + Mega-Menu */}
      <div className="relative border-t border-outline-subtle bg-surface-card">
        <nav aria-label="Categorías principales" className="max-w-7xl mx-auto px-6">
          <ul className="flex items-center gap-4 lg:gap-6 overflow-x-auto py-2.5">
            <li>
              <button
                type="button"
                aria-expanded={openMenu === 'nacional'}
                aria-controls="megamenu-bancos"
                onClick={() => setOpenMenu((cur) => (cur === 'nacional' ? null : 'nacional'))}
                className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded font-label text-label-lg transition-colors duration-state-change ease-state-change whitespace-nowrap ${
                  openMenu === 'nacional'
                    ? 'bg-surface-sage text-primary'
                    : 'text-on-surface hover:bg-surface-sage'
                }`}
              >
                <span>Bancos Nacionales</span>
                <span className="material-symbols-outlined text-[18px]" aria-hidden="true">
                  {openMenu === 'nacional' ? 'expand_less' : 'expand_more'}
                </span>
              </button>
            </li>
            <li>
              <button
                type="button"
                aria-expanded={openMenu === 'importado'}
                aria-controls="megamenu-bancos"
                onClick={() => setOpenMenu((cur) => (cur === 'importado' ? null : 'importado'))}
                className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded font-label text-label-lg transition-colors duration-state-change ease-state-change whitespace-nowrap ${
                  openMenu === 'importado'
                    ? 'bg-surface-sage text-primary'
                    : 'text-on-surface hover:bg-surface-sage'
                }`}
              >
                <span>Bancos Importados</span>
                <span className="material-symbols-outlined text-[18px]" aria-hidden="true">
                  {openMenu === 'importado' ? 'expand_less' : 'expand_more'}
                </span>
              </button>
            </li>
            <li>
              <Link
                to="/categoria/sustratos"
                className="inline-flex items-center px-3 py-1.5 rounded text-on-surface hover:bg-surface-sage font-label text-label-lg transition-colors duration-state-change ease-state-change whitespace-nowrap"
              >
                Sustratos y Tierras
              </Link>
            </li>
            <li>
              <Link
                to="/categoria/fertilizantes"
                className="inline-flex items-center px-3 py-1.5 rounded text-on-surface hover:bg-surface-sage font-label text-label-lg transition-colors duration-state-change ease-state-change whitespace-nowrap"
              >
                Fertilizantes
              </Link>
            </li>
            <li>
              <Link
                to="/categoria/accesorios"
                className="inline-flex items-center px-3 py-1.5 rounded text-on-surface hover:bg-surface-sage font-label text-label-lg transition-colors duration-state-change ease-state-change whitespace-nowrap"
              >
                Accesorios e Indoor
              </Link>
            </li>
          </ul>
        </nav>

        {/* Mega-Menu Overlay Dropdown */}
        {openMenu && (
          <div
            id="megamenu-bancos"
            role="region"
            aria-label={
              openMenu === 'nacional'
                ? 'Bancos Nacionales de Semillas'
                : 'Bancos Importados de Semillas'
            }
            className="absolute left-0 right-0 top-full z-50 bg-surface-card border-b border-outline-subtle shadow-megamenu"
          >
            <div className="max-w-7xl mx-auto px-6 py-6">
              <div className="flex items-center justify-between gap-4 mb-4">
                <div className="flex flex-wrap items-center gap-3">
                  <h2 className="font-headline text-headline-sm text-on-surface">
                    {openMenu === 'nacional'
                      ? 'Bancos Nacionales Registrados'
                      : 'Bancos Importados Oficiales'}
                  </h2>
                  <span
                    role="status"
                    className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-secondary-container text-on-secondary-container text-label-md font-label"
                  >
                    <span className="material-symbols-outlined text-[15px]" aria-hidden="true">
                      verified
                    </span>
                    Trazabilidad INASE
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => setOpenMenu(null)}
                  className="text-label-md text-primary hover:underline font-label"
                >
                  Cerrar menú
                </button>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                {activeMenuBanks.map((bank) => (
                  <Link
                    key={bank.id}
                    to={`/banco/${bank.slug}`}
                    className="bg-surface-sage hover:bg-primary-container rounded-lg p-4 flex items-center justify-between gap-3 transition-colors duration-state-change ease-state-change"
                  >
                    <div className="flex flex-col gap-0.5 min-w-0">
                      <span className="font-headline text-title-md text-on-surface truncate">
                        {bank.name}
                      </span>
                      <span className="text-body-sm text-on-surface-muted truncate">
                        {bank.tagline || bank.country}
                      </span>
                    </div>
                    <span className="px-2.5 py-1 rounded-full bg-surface-card text-primary text-label-md font-label tabular-nums shrink-0">
                      {bank.product_count || 0} {bank.product_count === 1 ? 'genética' : 'genéticas'}
                    </span>
                  </Link>
                ))}

                <Link
                  to={`/catalogo?category=semillas&origin_type=${openMenu}`}
                  className="bg-primary text-on-primary rounded-lg p-4 flex items-center justify-between gap-3 hover:bg-primary-hover transition-colors duration-state-change ease-state-change"
                >
                  <div className="flex flex-col gap-0.5">
                    <span className="font-headline text-title-md">
                      {openMenu === 'nacional'
                        ? 'Ver catálogo nacional'
                        : 'Ver catálogo importado'}
                    </span>
                    <span className="text-body-sm opacity-90">
                      {totalMenuGenetics} genéticas certificadas en stock
                    </span>
                  </div>
                  <span className="material-symbols-outlined text-[20px]" aria-hidden="true">
                    arrow_forward
                  </span>
                </Link>
              </div>
            </div>
          </div>
        )}
      </div>
    </header>
  );
}

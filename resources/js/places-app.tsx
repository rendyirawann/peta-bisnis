import React, { useEffect, useMemo, useState, useCallback } from 'react';
import { createRoot } from 'react-dom/client';

interface Place {
  id: number; place_id: string | null; name: string; category: string;
  rating: number | null; reviews_count: number | null;
  phone: string | null; whatsapp: string | null; email: string | null; website: string | null;
  address: string | null; latitude: number | null; longitude: number | null;
  images: string[] | null; maps_url: string | null; source: string;
}
interface Region { code: string; name: string; }
interface Paginated { data: Place[]; total: number; current_page: number; last_page: number; }

const CATS: Record<string, string> = { hotel: 'Hotel', cafe: 'Cafe', resto: 'Resto', wisata: 'Wisata', belanja: 'Belanja', umkm: 'UMKM', perusahaan: 'Perusahaan' };
const CAT_COLOR: Record<string, string> = {
  hotel: 'bg-indigo-100 text-indigo-700', cafe: 'bg-amber-100 text-amber-700', resto: 'bg-rose-100 text-rose-700',
  wisata: 'bg-emerald-100 text-emerald-700', belanja: 'bg-sky-100 text-sky-700', umkm: 'bg-fuchsia-100 text-fuchsia-700',
  perusahaan: 'bg-slate-200 text-slate-700',
};

function mapsLink(p: Place): string {
  if (p.maps_url) return p.maps_url;
  if (p.latitude != null && p.longitude != null)
    return `https://www.google.com/maps/search/?api=1&query=${p.latitude},${p.longitude}`;
  return `https://www.google.com/maps/search/${encodeURIComponent(p.name)}`;
}

function Stars({ rating }: { rating: number | null }) {
  if (!rating) return <span className="text-slate-400 text-sm">Belum ada rating</span>;
  return <span className="text-amber-500 font-semibold text-sm">★ {rating.toFixed(1)}</span>;
}

function Modal({ place, onClose }: { place: Place; onClose: () => void }) {
  useEffect(() => {
    const h = (e: KeyboardEvent) => e.key === 'Escape' && onClose();
    window.addEventListener('keydown', h);
    return () => window.removeEventListener('keydown', h);
  }, [onClose]);
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm" onClick={onClose}>
      <div className="bg-white rounded-2xl max-w-lg w-full overflow-hidden shadow-2xl" onClick={(e) => e.stopPropagation()}>
        <div className="h-44 bg-slate-100 relative">
          {place.images?.[0]
            ? <img src={place.images[0]} alt={place.name} className="w-full h-full object-cover" />
            : <div className="w-full h-full grid place-items-center text-5xl text-slate-300">📍</div>}
          <button onClick={onClose} className="absolute top-3 right-3 w-8 h-8 rounded-full bg-white/90 text-slate-700 grid place-items-center">✕</button>
          <span className={`absolute top-3 left-3 text-xs font-semibold px-2 py-1 rounded-full ${CAT_COLOR[place.category] ?? 'bg-slate-100'}`}>{CATS[place.category] ?? place.category}</span>
        </div>
        <div className="p-5">
          <h3 className="text-xl font-bold text-slate-900">{place.name}</h3>
          <div className="mt-1 flex items-center gap-2"><Stars rating={place.rating} />{place.reviews_count ? <span className="text-slate-400 text-sm">({place.reviews_count.toLocaleString()} ulasan)</span> : null}</div>
          {place.address && <p className="mt-3 text-sm text-slate-600">{place.address}</p>}
          <dl className="mt-3 grid grid-cols-2 gap-2 text-sm">
            {place.phone && <div><dt className="text-slate-400">Telepon</dt><dd>{place.phone}</dd></div>}
            {place.whatsapp && <div><dt className="text-slate-400">WhatsApp</dt><dd>{place.whatsapp}</dd></div>}
            {place.email && <div><dt className="text-slate-400">Email</dt><dd className="truncate">{place.email}</dd></div>}
            {place.website && <div><dt className="text-slate-400">Website</dt><dd className="truncate"><a className="text-emerald-700" href={place.website} target="_blank" rel="noreferrer">kunjungi</a></dd></div>}
            {place.latitude != null && <div><dt className="text-slate-400">Koordinat</dt><dd>{place.latitude}, {place.longitude}</dd></div>}
          </dl>
          <a href={mapsLink(place)} target="_blank" rel="noreferrer"
             className="mt-5 w-full inline-flex items-center justify-center gap-2 rounded-xl bg-blue-600 text-white font-semibold py-3 hover:bg-blue-700">
            🗺️ Buka di Google Maps
          </a>
        </div>
      </div>
    </div>
  );
}

function App({ base, initCat, initProv, initCity }: { base: string; initCat: string; initProv: string; initCity: string }) {
  const [provinces, setProvinces] = useState<Region[]>([]);
  const [cities, setCities] = useState<Region[]>([]);
  const [category, setCategory] = useState(initCat);
  const [province, setProvince] = useState(initProv);
  const [city, setCity] = useState(initCity);
  const [result, setResult] = useState<Paginated | null>(null);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [modal, setModal] = useState<Place | null>(null);

  useEffect(() => { fetch(`${base}/api/provinces`).then(r => r.json()).then(setProvinces); }, [base]);
  useEffect(() => {
    if (!province) { setCities([]); return; }
    fetch(`${base}/regions/cities/${province}`).then(r => r.json()).then(setCities);
  }, [province, base]);

  const load = useCallback((pg: number) => {
    setLoading(true);
    const qs = new URLSearchParams({ category, province, city, page: String(pg) });
    fetch(`${base}/api/places?${qs}`).then(r => r.json()).then((d: Paginated) => { setResult(d); setLoading(false); });
  }, [base, category, province, city]);

  useEffect(() => { load(page); }, [load, page]);
  const onFilter = (e: React.FormEvent) => { e.preventDefault(); setPage(1); load(1); };

  const places = result?.data ?? [];
  return (
    <div>
      <form onSubmit={onFilter} className="bg-white rounded-2xl shadow-xl p-3 grid grid-cols-1 sm:grid-cols-4 gap-3 -mt-8 relative z-10 max-w-5xl mx-auto">
        <select value={category} onChange={e => setCategory(e.target.value)} className="rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
          <option value="">Semua Kategori</option>
          {Object.entries(CATS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
        </select>
        <select value={province} onChange={e => { setProvince(e.target.value); setCity(''); }} className="rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
          <option value="">Semua Provinsi</option>
          {provinces.map(p => <option key={p.code} value={p.code}>{p.name}</option>)}
        </select>
        <select value={city} onChange={e => setCity(e.target.value)} className="rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
          <option value="">Semua Kota/Kab</option>
          {cities.map(c => <option key={c.code} value={c.code}>{c.name}</option>)}
        </select>
        <button className="rounded-xl bg-emerald-600 text-white font-semibold hover:bg-emerald-700 px-4 py-2.5">Cari Data</button>
      </form>

      <div className="max-w-7xl mx-auto px-4 py-10">
        <h2 className="text-xl font-bold text-slate-900 mb-6">{result?.total ?? 0} tempat ditemukan</h2>
        {loading ? <div className="py-20 text-center text-slate-400">Memuat…</div>
          : places.length === 0 ? (
            <div className="text-center py-20 bg-white rounded-2xl border border-dashed border-slate-300">
              <div className="text-5xl mb-3">🗺️</div><p className="text-slate-600 font-medium">Belum ada data untuk filter ini.</p>
            </div>
          ) : (
            <>
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
                {places.map(p => (
                  <button key={p.id} onClick={() => setModal(p)} className="text-left bg-white rounded-2xl border border-slate-200 overflow-hidden hover:shadow-lg hover:-translate-y-0.5 transition">
                    <div className="h-40 bg-slate-100 relative">
                      {p.images?.[0] ? <img src={p.images[0]} alt={p.name} className="w-full h-full object-cover" loading="lazy" />
                        : <div className="w-full h-full grid place-items-center text-4xl text-slate-300">📷</div>}
                      <span className={`absolute top-3 left-3 text-xs font-semibold px-2 py-1 rounded-full ${CAT_COLOR[p.category] ?? 'bg-slate-100'}`}>{CATS[p.category] ?? p.category}</span>
                    </div>
                    <div className="p-4">
                      <h3 className="font-semibold text-slate-900 line-clamp-1">{p.name}</h3>
                      <div className="mt-1 flex items-center gap-2"><Stars rating={p.rating} />{p.reviews_count ? <span className="text-slate-400 text-sm">({p.reviews_count.toLocaleString()})</span> : null}</div>
                      <p className="mt-2 text-sm text-slate-500 line-clamp-2">{p.address ?? '—'}</p>
                      <span className="mt-3 inline-block text-xs font-semibold text-emerald-700">Klik untuk lihat & buka di Maps →</span>
                    </div>
                  </button>
                ))}
              </div>
              {result && result.last_page > 1 && (
                <div className="mt-8 flex justify-center gap-2">
                  <button disabled={page <= 1} onClick={() => setPage(page - 1)} className="px-4 py-2 rounded-lg bg-white border border-slate-200 disabled:opacity-40">‹ Sebelumnya</button>
                  <span className="px-4 py-2 text-slate-500">Hal {result.current_page} / {result.last_page}</span>
                  <button disabled={page >= result.last_page} onClick={() => setPage(page + 1)} className="px-4 py-2 rounded-lg bg-white border border-slate-200 disabled:opacity-40">Berikutnya ›</button>
                </div>
              )}
            </>
          )}
      </div>
      {modal && <Modal place={modal} onClose={() => setModal(null)} />}
    </div>
  );
}

const el = document.getElementById('places-app');
if (el) {
  createRoot(el).render(
    <App base={el.dataset.base ?? ''} initCat={el.dataset.category ?? ''} initProv={el.dataset.province ?? ''} initCity={el.dataset.city ?? ''} />
  );
}

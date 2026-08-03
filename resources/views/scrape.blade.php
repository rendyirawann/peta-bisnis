@extends('layouts.app')
@section('title', 'Tambah Data Scraping — PetaBisnis')
@php $badge=['queued'=>'bg-slate-100 text-slate-700','running'=>'bg-blue-100 text-blue-700','done'=>'bg-emerald-100 text-emerald-700','failed'=>'bg-rose-100 text-rose-700']; @endphp
@section('content')
<section class="max-w-5xl mx-auto px-4 py-10">
    <h1 class="text-2xl font-bold text-slate-900">Tambah Data dari Peta</h1>
    <p class="text-slate-500 mt-1">Pilih wilayah & kategori. Sistem akan men-scrape data tempat dari peta. Jika wilayah+kategori sudah pernah di-scrape, hanya <b>Superadmin</b> yang dapat memperbaruinya.</p>

    <form method="POST" action="{{ route('scrape.store') }}" class="mt-6 bg-white rounded-2xl border border-slate-200 p-5 grid grid-cols-1 sm:grid-cols-3 gap-4">
        @csrf
        <div>
            <label class="block text-sm font-medium mb-1">Provinsi</label>
            <select name="province_code" id="province" required class="w-full rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
                <option value="">Pilih provinsi</option>
                @foreach ($provinces as $p)<option value="{{ $p->code }}" @selected(old('province_code')===$p->code)>{{ $p->name }}</option>@endforeach
            </select>
        </div>
        <div>
            <label class="block text-sm font-medium mb-1">Kota/Kabupaten</label>
            <select name="city_code" id="city" required class="w-full rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
                <option value="">Pilih provinsi dulu</option>
            </select>
        </div>
        <div>
            <label class="block text-sm font-medium mb-1">Kategori</label>
            <select name="category" required class="w-full rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
                <option value="">Pilih kategori</option>
                <option value="hotel" @selected(old('category')==='hotel')>Hotel</option>
                <option value="cafe" @selected(old('category')==='cafe')>Cafe</option>
                <option value="resto" @selected(old('category')==='resto')>Resto</option>
                <option value="wisata" @selected(old('category')==='wisata')>Wisata</option>
                <option value="belanja" @selected(old('category')==='belanja')>Belanja</option>
                <option value="umkm" @selected(old('category')==='umkm')>UMKM</option>
                <option value="perusahaan" @selected(old('category')==='perusahaan')>Perusahaan (PT/CV)</option>
            </select>
        </div>
        <div class="sm:col-span-3">
            <button class="px-5 py-2.5 rounded-xl bg-emerald-600 text-white font-semibold hover:bg-emerald-700">Mulai Scraping</button>
            @guest <span class="ml-3 text-sm text-slate-500">Login Superadmin untuk men-scrape ulang data yang sudah ada.</span>@endguest
        </div>
    </form>

    <h2 class="text-lg font-bold text-slate-900 mt-10 mb-3">Riwayat Scraping Terakhir</h2>
    <div class="bg-white rounded-2xl border border-slate-200 overflow-hidden">
        <table class="w-full text-sm">
            <thead class="bg-slate-50 text-slate-500 text-left">
                <tr><th class="px-4 py-3">Wilayah</th><th class="px-4 py-3">Kategori</th><th class="px-4 py-3">Status</th><th class="px-4 py-3">Hasil</th><th class="px-4 py-3">Waktu</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
                @forelse ($runs as $r)
                <tr>
                    <td class="px-4 py-3">{{ $r->city->name ?? $r->city_code }}, {{ $r->province->name ?? $r->province_code }}</td>
                    <td class="px-4 py-3 capitalize">{{ $r->category }}</td>
                    <td class="px-4 py-3"><span class="px-2 py-1 rounded-full text-xs font-medium {{ $badge[$r->status] ?? 'bg-slate-100' }}">{{ $r->status }}</span> @if($r->is_refresh)<span class="text-xs text-indigo-500">(refresh)</span>@endif</td>
                    <td class="px-4 py-3">{{ $r->places_found }} tempat</td>
                    <td class="px-4 py-3 text-slate-400">{{ $r->created_at->diffForHumans() }}</td>
                </tr>
                @empty
                <tr><td colspan="5" class="px-4 py-8 text-center text-slate-400">Belum ada riwayat scraping.</td></tr>
                @endforelse
            </tbody>
        </table>
    </div>
</section>
@push('scripts')
<script>
const CITIES_URL = "{{ url('/regions/cities') }}";
const provSel = document.getElementById('province'), citySel = document.getElementById('city');
const oldCity = @json(old('city_code'));
async function loadCities(){
    if(!provSel.value){ citySel.innerHTML='<option value="">Pilih provinsi dulu</option>'; return; }
    citySel.innerHTML='<option>Memuat...</option>';
    const data = await (await fetch(`${CITIES_URL}/${provSel.value}`)).json();
    citySel.innerHTML='<option value="">Pilih kota/kabupaten</option>'+data.map(c=>`<option value="${c.code}" ${c.code===oldCity?'selected':''}>${c.name}</option>`).join('');
}
provSel?.addEventListener('change', loadCities);
if(provSel?.value) loadCities();
</script>
@endpush
@endsection

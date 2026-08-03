@extends('layouts.app')
@section('title', 'Dashboard Superadmin — PetaBisnis')
@php $badge=['queued'=>'bg-slate-100 text-slate-700','running'=>'bg-blue-100 text-blue-700','done'=>'bg-emerald-100 text-emerald-700','failed'=>'bg-rose-100 text-rose-700']; @endphp
@section('content')
<section class="max-w-7xl mx-auto px-4 py-10">
    <h1 class="text-2xl font-bold text-slate-900">Dashboard Superadmin</h1>
    <div class="grid grid-cols-3 gap-4 mt-6">
        <div class="bg-white rounded-2xl border border-slate-200 p-5"><div class="text-3xl font-bold">{{ number_format($stats['places']) }}</div><div class="text-slate-500 text-sm">Total tempat</div></div>
        <div class="bg-white rounded-2xl border border-slate-200 p-5"><div class="text-3xl font-bold">{{ number_format($stats['runs']) }}</div><div class="text-slate-500 text-sm">Total scrape run</div></div>
        <div class="bg-white rounded-2xl border border-slate-200 p-5"><div class="text-3xl font-bold">{{ number_format($stats['done']) }}</div><div class="text-slate-500 text-sm">Selesai</div></div>
    </div>

    <div class="mt-8 bg-white rounded-2xl border border-slate-200 p-5">
        <h2 class="font-bold text-slate-900 mb-3">Scrape / Perbarui Data (Superadmin bisa scrape ulang)</h2>
        <form method="POST" action="{{ route('scrape.store') }}" class="grid grid-cols-1 sm:grid-cols-4 gap-3">
            @csrf
            <select name="province_code" id="province" required class="rounded-xl border-slate-200"><option value="">Provinsi</option>@foreach($provinces as $p)<option value="{{ $p->code }}">{{ $p->name }}</option>@endforeach</select>
            <select name="city_code" id="city" required class="rounded-xl border-slate-200"><option value="">Kota/Kab</option></select>
            <select name="category" required class="rounded-xl border-slate-200"><option value="">Kategori</option><option value="hotel">Hotel</option><option value="cafe">Cafe</option><option value="resto">Resto</option><option value="wisata">Wisata</option><option value="belanja">Belanja</option><option value="umkm">UMKM</option><option value="perusahaan">Perusahaan (PT/CV)</option></select>
            <button class="rounded-xl bg-emerald-600 text-white font-semibold hover:bg-emerald-700 py-2.5">Scrape / Perbarui</button>
        </form>
    </div>

    <h2 class="text-lg font-bold text-slate-900 mt-8 mb-3">Semua Scrape Run</h2>
    <div class="bg-white rounded-2xl border border-slate-200 overflow-hidden">
        <table class="w-full text-sm">
            <thead class="bg-slate-50 text-slate-500 text-left"><tr><th class="px-4 py-3">#</th><th class="px-4 py-3">Wilayah</th><th class="px-4 py-3">Kategori</th><th class="px-4 py-3">Status</th><th class="px-4 py-3">Hasil</th><th class="px-4 py-3">Oleh</th><th class="px-4 py-3">Waktu</th></tr></thead>
            <tbody class="divide-y divide-slate-100">
                @forelse ($runs as $r)
                <tr>
                    <td class="px-4 py-3 text-slate-400">{{ $r->id }}</td>
                    <td class="px-4 py-3">{{ $r->city->name ?? $r->city_code }}, {{ $r->province->name ?? $r->province_code }}</td>
                    <td class="px-4 py-3 capitalize">{{ $r->category }}</td>
                    <td class="px-4 py-3"><span class="px-2 py-1 rounded-full text-xs font-medium {{ $badge[$r->status] ?? 'bg-slate-100' }}">{{ $r->status }}</span>@if($r->is_refresh)<span class="text-xs text-indigo-500"> refresh</span>@endif @if($r->error)<span title="{{ $r->error }}" class="text-rose-400">⚠</span>@endif</td>
                    <td class="px-4 py-3">{{ $r->places_found }}</td>
                    <td class="px-4 py-3 text-slate-400">{{ $r->requested_by ? '#'.$r->requested_by : 'publik' }}</td>
                    <td class="px-4 py-3 text-slate-400">{{ $r->created_at->diffForHumans() }}</td>
                </tr>
                @empty <tr><td colspan="7" class="px-4 py-8 text-center text-slate-400">Belum ada run.</td></tr> @endforelse
            </tbody>
        </table>
    </div>
    <div class="mt-4">{{ $runs->links() }}</div>
</section>
@push('scripts')
<script>
const CITIES_URL = "{{ url('/regions/cities') }}";
const provSel=document.getElementById('province'),citySel=document.getElementById('city');
provSel?.addEventListener('change',async()=>{citySel.innerHTML='<option>...</option>';const d=await(await fetch(`${CITIES_URL}/${provSel.value}`)).json();citySel.innerHTML='<option value="">Kota/Kab</option>'+d.map(c=>`<option value="${c.code}">${c.name}</option>`).join('');});
</script>
@endpush
@endsection

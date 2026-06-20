@extends('layouts.app')
@section('title', $place->name.' — PetaBisnis')
@section('content')
<section class="max-w-4xl mx-auto px-4 py-10">
    <a href="{{ route('home') }}" class="text-sm text-emerald-700">← Kembali</a>
    <h1 class="text-2xl font-bold text-slate-900 mt-2">{{ $place->name }}</h1>
    <div class="mt-1 text-sm text-slate-500 capitalize">{{ \App\Models\Place::CATEGORIES[$place->category] ?? $place->category }} · {{ $place->city->name ?? '' }}</div>
    @if($place->rating)<div class="mt-2 text-amber-500 font-semibold">★ {{ number_format($place->rating,1) }} <span class="text-slate-400">({{ number_format($place->reviews_count) }} ulasan)</span></div>@endif
    @if(!empty($place->images))<div class="mt-4 grid grid-cols-2 sm:grid-cols-3 gap-2">@foreach(array_slice($place->images,0,6) as $img)<img src="{{ $img }}" class="rounded-xl h-32 w-full object-cover" loading="lazy">@endforeach</div>@endif
    <dl class="mt-6 grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
        <div><dt class="text-slate-400">Alamat</dt><dd>{{ $place->address ?: '-' }}</dd></div>
        <div><dt class="text-slate-400">Koordinat</dt><dd>{{ $place->latitude }}, {{ $place->longitude }}</dd></div>
        <div><dt class="text-slate-400">Telepon</dt><dd>{{ $place->phone ?: '-' }}</dd></div>
        <div><dt class="text-slate-400">WhatsApp</dt><dd>{{ $place->whatsapp ?: '-' }}</dd></div>
        <div><dt class="text-slate-400">Email</dt><dd>{{ $place->email ?: '-' }}</dd></div>
        <div><dt class="text-slate-400">Website</dt><dd>@if($place->website)<a href="{{ $place->website }}" class="text-emerald-700" target="_blank">{{ $place->website }}</a>@else - @endif</dd></div>
        <div><dt class="text-slate-400">Kontak Person</dt><dd>{{ $place->contact_person ?: '-' }}</dd></div>
    </dl>
    @if($place->latitude)<a href="https://www.google.com/maps/search/?api=1&query={{ $place->latitude }},{{ $place->longitude }}" target="_blank" class="inline-block mt-6 px-5 py-2.5 rounded-xl bg-blue-600 text-white font-semibold">Buka di Peta</a>@endif
</section>
@endsection

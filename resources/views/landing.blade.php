@extends('layouts.app')
@section('title', 'PetaBisnis — Direktori Hotel, Cafe & Resto di Peta')
@section('content')
<section class="relative overflow-hidden bg-gradient-to-br from-emerald-700 via-emerald-600 to-teal-600 text-white pb-16">
    <div class="absolute inset-0 opacity-10" style="background-image:radial-gradient(circle at 20% 20%, white 1px, transparent 1px);background-size:24px 24px"></div>
    <div class="relative max-w-7xl mx-auto px-4 py-16 sm:py-20">
        <h1 class="text-3xl sm:text-5xl font-extrabold tracking-tight max-w-3xl">Temukan Hotel, Cafe & Resto dari Peta — lengkap dengan rating & kontak.</h1>
        <p class="mt-4 text-emerald-50/90 max-w-2xl text-lg">Direktori bisnis berbasis lokasi: rating, ulasan, alamat, koordinat, telepon, WhatsApp & email — terkumpul per kota. Klik tempat untuk membukanya di Google Maps.</p>
        <div class="mt-8 flex flex-wrap gap-6 text-sm">
            <div><span class="text-2xl font-bold">{{ number_format($stats['total']) }}</span> <span class="text-emerald-100">total tempat</span></div>
            <div><span class="text-2xl font-bold">{{ number_format($stats['hotel']) }}</span> <span class="text-emerald-100">hotel</span></div>
            <div><span class="text-2xl font-bold">{{ number_format($stats['cafe']) }}</span> <span class="text-emerald-100">cafe</span></div>
            <div><span class="text-2xl font-bold">{{ number_format($stats['resto']) }}</span> <span class="text-emerald-100">resto</span></div>
        </div>
    </div>
</section>

<div class="max-w-7xl mx-auto px-4">
    <div id="places-app" data-base="{{ url('/') }}" data-category="{{ $category }}" data-province="{{ $province }}" data-city="{{ $city }}"></div>
</div>
@vite('resources/js/places-app.tsx')
@endsection

<!DOCTYPE html>
<html lang="id" class="scroll-smooth">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <meta name="csrf-token" content="{{ csrf_token() }}">
    <title>@yield('title', 'PetaBisnis — Direktori Hotel, Cafe & Resto di Peta')</title>
    <meta name="description" content="Direktori bisnis berbasis peta: hotel, cafe, dan resto lengkap dengan rating, kontak, koordinat, dan alamat.">
    @vite(['resources/css/app.css', 'resources/js/app.js'])
</head>
<body class="bg-slate-50 text-slate-800 antialiased min-h-screen flex flex-col">
<header class="sticky top-0 z-40 backdrop-blur bg-white/80 border-b border-slate-200">
    <div class="max-w-7xl mx-auto px-4 h-16 flex items-center justify-between">
        <a href="{{ route('home') }}" class="flex items-center gap-2 font-bold text-lg text-slate-900">
            <span class="grid place-items-center w-9 h-9 rounded-xl bg-emerald-600 text-white">📍</span>
            Peta<span class="text-emerald-600">Bisnis</span>
        </a>
        <nav class="flex items-center gap-1 text-sm font-medium">
            <a href="{{ route('home') }}" class="px-3 py-2 rounded-lg hover:bg-slate-100">Beranda</a>
            <a href="{{ route('scrape.create') }}" class="px-3 py-2 rounded-lg hover:bg-slate-100">Tambah Data</a>
            @auth
                <a href="{{ route('admin.dashboard') }}" class="px-3 py-2 rounded-lg hover:bg-slate-100">Dashboard</a>
                <form method="POST" action="{{ route('logout') }}" class="inline">@csrf
                    <button class="px-3 py-2 rounded-lg text-rose-600 hover:bg-rose-50">Logout</button>
                </form>
            @else
                <a href="{{ route('login') }}" class="px-3 py-2 rounded-lg bg-slate-900 text-white hover:bg-slate-700">Login Superadmin</a>
            @endauth
        </nav>
    </div>
</header>

@if (session('success') || session('error') || $errors->any())
<div class="max-w-7xl mx-auto px-4 mt-4">
    @if (session('success'))<div class="rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800 px-4 py-3 text-sm">{{ session('success') }}</div>@endif
    @if (session('error'))<div class="rounded-xl bg-amber-50 border border-amber-200 text-amber-800 px-4 py-3 text-sm">{{ session('error') }}</div>@endif
    @if ($errors->any())<div class="rounded-xl bg-rose-50 border border-rose-200 text-rose-800 px-4 py-3 text-sm">{{ $errors->first() }}</div>@endif
</div>
@endif

<main class="flex-1">@yield('content')</main>

<footer class="border-t border-slate-200 bg-white mt-16">
    <div class="max-w-7xl mx-auto px-4 py-8 text-sm text-slate-500 flex flex-col sm:flex-row justify-between gap-2">
        <span>© {{ date('Y') }} PetaBisnis — direktori bisnis berbasis peta.</span>
        <span>Data dikumpulkan untuk riset direktori. Hormati privasi & ketentuan sumber.</span>
    </div>
</footer>
@stack('scripts')
</body>
</html>

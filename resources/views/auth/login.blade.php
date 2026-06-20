@extends('layouts.app')
@section('title', 'Login Superadmin — PetaBisnis')
@section('content')
<section class="max-w-md mx-auto px-4 py-16">
    <div class="bg-white rounded-2xl border border-slate-200 p-8">
        <h1 class="text-2xl font-bold text-slate-900">Login Superadmin</h1>
        <p class="text-slate-500 text-sm mt-1">Hanya Superadmin yang dapat memperbarui (scrape ulang) data.</p>
        <form method="POST" action="{{ route('login') }}" class="mt-6 space-y-4">
            @csrf
            <div>
                <label class="block text-sm font-medium mb-1">Email</label>
                <input type="email" name="email" value="{{ old('email') }}" required autofocus class="w-full rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
            </div>
            <div>
                <label class="block text-sm font-medium mb-1">Password</label>
                <input type="password" name="password" required class="w-full rounded-xl border-slate-200 focus:border-emerald-500 focus:ring-emerald-500">
            </div>
            <label class="flex items-center gap-2 text-sm text-slate-600"><input type="checkbox" name="remember" class="rounded border-slate-300 text-emerald-600"> Ingat saya</label>
            <button class="w-full py-2.5 rounded-xl bg-slate-900 text-white font-semibold hover:bg-slate-700">Masuk</button>
        </form>
    </div>
</section>
@endsection

<?php
namespace App\Http\Controllers;
use App\Models\{ScrapeRun, Province, City, Place};
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
class ScrapeController extends Controller {
    public function create() {
        $provinces = Province::orderBy('name')->get();
        $runs = ScrapeRun::with(['province', 'city'])->latest()->limit(20)->get();
        return view('scrape', compact('provinces', 'runs'));
    }

    public function store(Request $request) {
        $data = $request->validate([
            'province_code' => 'required|exists:provinces,code',
            'city_code'     => 'required|exists:cities,code',
            'category'      => 'required|in:hotel,cafe,resto,wisata,belanja,umkm,perusahaan',
        ]);

        $isSuper = Auth::check() && Auth::user()->role === 'Superadmin';

        $doneBefore = ScrapeRun::where('province_code', $data['province_code'])
            ->where('city_code', $data['city_code'])
            ->where('category', $data['category'])
            ->where('status', 'done')->exists();

        // Sudah pernah di-scrape -> hanya Superadmin yang boleh perbarui
        if ($doneBefore && !$isSuper) {
            return back()->with('error', 'Data wilayah & kategori ini sudah pernah di-scrape. Hanya Superadmin yang dapat memperbarui (scrape ulang). Silakan login sebagai Superadmin.');
        }

        // Cegah antrian dobel untuk kombinasi yang sama
        $pending = ScrapeRun::where('province_code', $data['province_code'])
            ->where('city_code', $data['city_code'])
            ->where('category', $data['category'])
            ->whereIn('status', ['queued', 'running'])->exists();
        if ($pending) {
            return back()->with('error', 'Scrape untuk kombinasi ini sedang berjalan/antri. Tunggu sampai selesai.');
        }

        ScrapeRun::create([
            'province_code' => $data['province_code'],
            'city_code'     => $data['city_code'],
            'category'      => $data['category'],
            'status'        => 'queued',
            'is_refresh'    => $doneBefore && $isSuper,
            'requested_by'  => Auth::id(),
        ]);

        $msg = $doneBefore ? 'Pembaruan (re-scrape) dimasukkan ke antrian oleh Superadmin.' : 'Permintaan scrape dimasukkan ke antrian. Data akan muncul setelah selesai.';
        return back()->with('success', $msg);
    }
}

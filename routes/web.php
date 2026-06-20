<?php
use Illuminate\Support\Facades\Route;
use App\Http\Controllers\{LandingController, RegionController, ScrapeController, PlacesApiController};
use App\Http\Controllers\Auth\LoginController;
use App\Http\Controllers\Admin\DashboardController;

Route::get('/', [LandingController::class, 'index'])->name('home');
Route::get('/place/{place}', [LandingController::class, 'show'])->name('place.show');
Route::get('/regions/cities/{province}', [RegionController::class, 'cities'])->name('regions.cities');

Route::get('/api/provinces', [PlacesApiController::class, 'provinces']);
Route::get('/api/places', [PlacesApiController::class, 'places']);

Route::get('/tambah-data', [ScrapeController::class, 'create'])->name('scrape.create');
Route::post('/scrape', [ScrapeController::class, 'store'])->name('scrape.store');

Route::get('/login', [LoginController::class, 'show'])->name('login')->middleware('guest');
Route::post('/login', [LoginController::class, 'login'])->middleware('guest');
Route::post('/logout', [LoginController::class, 'logout'])->name('logout');

Route::middleware('auth')->prefix('admin')->group(function () {
    Route::get('/', [DashboardController::class, 'index'])->name('admin.dashboard');
});

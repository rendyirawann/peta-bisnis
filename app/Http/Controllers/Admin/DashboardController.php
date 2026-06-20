<?php
namespace App\Http\Controllers\Admin;
use App\Http\Controllers\Controller;
use App\Models\{ScrapeRun, Place, Province};
class DashboardController extends Controller {
    public function index() {
        $runs = ScrapeRun::with(['province', 'city'])->latest()->paginate(20);
        $provinces = Province::orderBy('name')->get();
        $stats = [
            'places' => Place::count(),
            'runs'   => ScrapeRun::count(),
            'done'   => ScrapeRun::where('status', 'done')->count(),
        ];
        return view('admin.dashboard', compact('runs', 'provinces', 'stats'));
    }
}

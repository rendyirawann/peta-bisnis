<?php
namespace App\Http\Controllers;
use App\Models\Place;
use Illuminate\Http\Request;
class LandingController extends Controller {
    public function index(Request $request) {
        $stats = [
            'total' => Place::count(),
            'hotel' => Place::where('category', 'hotel')->count(),
            'cafe'  => Place::where('category', 'cafe')->count(),
            'resto' => Place::where('category', 'resto')->count(),
        ];
        return view('landing', [
            'stats'    => $stats,
            'category' => $request->query('category', ''),
            'province' => $request->query('province', ''),
            'city'     => $request->query('city', ''),
        ]);
    }
    public function show(Place $place) { return view('place', compact('place')); }
}

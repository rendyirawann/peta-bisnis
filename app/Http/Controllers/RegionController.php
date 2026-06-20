<?php
namespace App\Http\Controllers;
use App\Models\City;
class RegionController extends Controller {
    public function cities(string $province) {
        return City::where('province_code', $province)->orderBy('name')
            ->get(['code', 'name']);
    }
}

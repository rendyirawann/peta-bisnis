<?php
namespace App\Http\Controllers;
use App\Models\{Place, Province};
use Illuminate\Http\Request;
class PlacesApiController extends Controller {
    public function provinces() {
        return Province::orderBy('name')->get(['code', 'name']);
    }
    public function places(Request $request) {
        $q = Place::query();
        if (($c = $request->query('category')) && isset(Place::CATEGORIES[$c])) $q->where('category', $c);
        if ($p = $request->query('province')) $q->where('province_code', $p);
        if ($ci = $request->query('city')) $q->where('city_code', $ci);
        return $q->orderByDesc('rating')->orderByDesc('reviews_count')
            ->paginate(12, [
                'id','place_id','name','category','rating','reviews_count','phone','whatsapp',
                'email','website','address','latitude','longitude','images','maps_url','source',
            ])->withQueryString();
    }
}

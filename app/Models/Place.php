<?php
namespace App\Models;
use Illuminate\Database\Eloquent\Model;
class Place extends Model {
    protected $fillable = [
        'place_id','name','category','province_code','city_code','rating','reviews_count',
        'phone','whatsapp','email','website','contact_person','address','latitude','longitude',
        'images','maps_url','source','scrape_run_id','scraped_at',
    ];
    protected $casts = [
        'images' => 'array', 'rating' => 'float', 'reviews_count' => 'integer',
        'latitude' => 'float', 'longitude' => 'float', 'scraped_at' => 'datetime',
    ];
    public const CATEGORIES = ['hotel' => 'Hotel', 'cafe' => 'Cafe', 'resto' => 'Resto', 'wisata' => 'Wisata', 'belanja' => 'Belanja', 'umkm' => 'UMKM', 'perusahaan' => 'Perusahaan'];
    public function province() { return $this->belongsTo(Province::class, 'province_code', 'code'); }
    public function city() { return $this->belongsTo(City::class, 'city_code', 'code'); }
}

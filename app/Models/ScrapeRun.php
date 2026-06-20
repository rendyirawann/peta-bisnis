<?php
namespace App\Models;
use Illuminate\Database\Eloquent\Model;
class ScrapeRun extends Model {
    protected $fillable = [
        'province_code','city_code','category','status','places_found','error',
        'is_refresh','requested_by','started_at','finished_at',
    ];
    protected $casts = [
        'is_refresh' => 'boolean', 'started_at' => 'datetime', 'finished_at' => 'datetime',
    ];
    public function province() { return $this->belongsTo(Province::class, 'province_code', 'code'); }
    public function city() { return $this->belongsTo(City::class, 'city_code', 'code'); }
}

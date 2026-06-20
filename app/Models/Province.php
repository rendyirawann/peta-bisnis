<?php
namespace App\Models;
use Illuminate\Database\Eloquent\Model;
class Province extends Model {
    public $incrementing = false;
    protected $keyType = 'string';
    protected $primaryKey = 'code';
    protected $fillable = ['code', 'name'];
    public function cities() { return $this->hasMany(City::class, 'province_code', 'code'); }
}

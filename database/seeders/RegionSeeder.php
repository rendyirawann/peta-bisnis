<?php
namespace Database\Seeders;
use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Str;
use App\Models\{Province, City};
class RegionSeeder extends Seeder {
    public function run(): void {
        $base = 'https://raw.githubusercontent.com/emsifa/api-wilayah-indonesia/master/static/api';
        $provs = Http::retry(3, 800)->timeout(25)->get("$base/provinces.json")->json();
        if (!is_array($provs)) { $this->command->error('Gagal ambil provinces.json'); return; }
        $totalCity = 0;
        foreach ($provs as $p) {
            Province::updateOrCreate(['code' => $p['id']], ['name' => Str::title($p['name'])]);
            $regs = Http::retry(3, 800)->timeout(25)->get("$base/regencies/{$p['id']}.json")->json();
            if (is_array($regs)) {
                foreach ($regs as $r) {
                    City::updateOrCreate(['code' => $r['id']], [
                        'province_code' => $r['province_id'], 'name' => Str::title($r['name']),
                    ]);
                    $totalCity++;
                }
            }
        }
        $this->command->info('Wilayah: ' . count($provs) . ' provinsi, ' . $totalCity . ' kab/kota.');
    }
}

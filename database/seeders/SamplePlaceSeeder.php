<?php
namespace Database\Seeders;
use Illuminate\Database\Seeder;
use App\Models\Place;
class SamplePlaceSeeder extends Seeder {
    public function run(): void {
        // Contoh data Medan (source=seed) agar landing langsung tampil; akan dilengkapi hasil scrape nyata.
        $samples = [
            ['JW Marriott Hotel Medan', 'hotel', 4.6, 5200, 'Jl. Putri Hijau No.10, Medan', 3.5972, 98.6770],
            ['Grand Aston City Hall Medan', 'hotel', 4.5, 4100, 'Jl. Balai Kota No.1, Medan', 3.5896, 98.6789],
            ['Santika Premiere Dyandra Medan', 'hotel', 4.5, 3300, 'Jl. Kapten Maulana Lubis No.7, Medan', 3.5901, 98.6745],
            ['Kopi Tiam Apek', 'cafe', 4.5, 2100, 'Jl. Selat Panjang, Medan', 3.5862, 98.6810],
            ['Macehat Coffee', 'cafe', 4.6, 1500, 'Jl. Sei Batang Serangan, Medan', 3.5710, 98.6500],
            ['Kok Tong Coffee', 'cafe', 4.4, 1800, 'Jl. Cirebon, Medan', 3.5905, 98.6822],
            ['Soto Kesawan', 'resto', 4.5, 2600, 'Jl. Ahmad Yani VII, Kesawan, Medan', 3.5889, 98.6797],
            ['Tip Top Restaurant', 'resto', 4.4, 7400, 'Jl. Ahmad Yani No.92, Kesawan, Medan', 3.5884, 98.6792],
            ['RM Garuda', 'resto', 4.4, 3900, 'Jl. Pemuda No.20C, Medan', 3.5895, 98.6840],
        ];
        foreach ($samples as [$name, $cat, $rating, $reviews, $addr, $lat, $lng]) {
            Place::updateOrCreate(
                ['place_id' => 'seed-' . md5($name)],
                ['name' => $name, 'category' => $cat, 'province_code' => '12', 'city_code' => '1275',
                 'rating' => $rating, 'reviews_count' => $reviews, 'address' => $addr,
                 'latitude' => $lat, 'longitude' => $lng, 'source' => 'seed', 'scraped_at' => now()]
            );
        }
        $this->command->info('Sample places Medan: ' . count($samples));
    }
}

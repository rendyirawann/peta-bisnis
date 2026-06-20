<?php
namespace Database\Seeders;
use Illuminate\Database\Seeder;
use App\Models\User;
use Illuminate\Support\Facades\Hash;
class SuperadminSeeder extends Seeder {
    public function run(): void {
        User::updateOrCreate(['email' => 'superadmin@gmail.com'], [
            'name' => 'Super Admin', 'password' => Hash::make('12qwaszx123!!@@##'),
            'role' => 'Superadmin', 'email_verified_at' => now(),
        ]);
        $this->command->info('Superadmin: superadmin@gmail.com / 12qwaszx123!!@@##');
    }
}

<?php
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
return new class extends Migration {
    public function up(): void {
        Schema::create('places', function (Blueprint $table) {
            $table->id();
            $table->string('place_id')->nullable()->unique();
            $table->string('name');
            $table->string('category', 20)->index();           // hotel, cafe, resto
            $table->string('province_code', 10)->nullable()->index();
            $table->string('city_code', 10)->nullable()->index();
            $table->decimal('rating', 3, 2)->nullable();
            $table->integer('reviews_count')->nullable();
            $table->string('phone')->nullable();
            $table->string('whatsapp')->nullable();
            $table->string('email')->nullable();
            $table->string('website', 500)->nullable();
            $table->string('contact_person')->nullable();
            $table->text('address')->nullable();
            $table->decimal('latitude', 10, 7)->nullable();
            $table->decimal('longitude', 10, 7)->nullable();
            $table->json('images')->nullable();
            $table->string('maps_url', 1000)->nullable();
            $table->string('source', 30)->default('gmaps');
            $table->unsignedBigInteger('scrape_run_id')->nullable()->index();
            $table->timestamp('scraped_at')->nullable();
            $table->timestamps();
            $table->index(['category', 'province_code', 'city_code']);
        });
    }
    public function down(): void { Schema::dropIfExists('places'); }
};

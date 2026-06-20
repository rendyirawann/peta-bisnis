<?php
use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;
return new class extends Migration {
    public function up(): void {
        Schema::create('scrape_runs', function (Blueprint $table) {
            $table->id();
            $table->string('province_code', 10);
            $table->string('city_code', 10);
            $table->string('category', 20);                    // hotel, cafe, resto
            $table->string('status', 20)->default('queued');   // queued, running, done, failed
            $table->integer('places_found')->default(0);
            $table->text('error')->nullable();
            $table->boolean('is_refresh')->default(false);     // re-scrape oleh Superadmin
            $table->unsignedBigInteger('requested_by')->nullable();
            $table->timestamp('started_at')->nullable();
            $table->timestamp('finished_at')->nullable();
            $table->timestamps();
            $table->index(['province_code', 'city_code', 'category']);
            $table->index('status');
        });
    }
    public function down(): void { Schema::dropIfExists('scrape_runs'); }
};

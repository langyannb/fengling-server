<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    /**
     * Run the migrations.
     */
    public function up(): void
    {
        Schema::create('apps', function (Blueprint $table) {
            $table->id();
            $table->unsignedInteger('category_id')->nullable()->index();
            $table->string('name', 100);
            $table->string('icon')->default('');
            $table->string('version', 50)->default('');
            $table->text('description')->nullable();
            $table->string('package_name', 100)->default('');
            $table->unsignedInteger('download_count')->default(0);
            $table->decimal('rating', 2, 1)->default(0);
            $table->integer('sort_order')->default(0);
            $table->boolean('is_active')->default(true)->index();
            $table->timestamps();
        });
    }

    /**
     * Reverse the migrations.
     */
    public function down(): void
    {
        Schema::dropIfExists('apps');
    }
};

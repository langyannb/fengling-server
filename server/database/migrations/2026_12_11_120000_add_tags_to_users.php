<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

/** 线上 users 有 tags 列，早期对齐脚本没有；补上且对已存在的库幂等 */
return new class extends Migration
{
    public function up(): void
    {
        if (! Schema::hasColumn('users', 'tags')) {
            Schema::table('users', function (Blueprint $table) {
                $table->string('tags')->default('')->after('bio');
            });
        }
    }

    public function down(): void
    {
        if (Schema::hasColumn('users', 'tags')) {
            Schema::table('users', function (Blueprint $table) {
                $table->dropColumn('tags');
            });
        }
    }
};

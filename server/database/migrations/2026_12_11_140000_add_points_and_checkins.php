<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

/** 积分 + 签到：users.points、points_log、checkins，幂等 */
return new class extends Migration
{
    public function up(): void
    {
        if (! Schema::hasColumn('users', 'points')) {
            Schema::table('users', function (Blueprint $table) {
                $table->integer('points')->default(0)->after('is_active');
            });
        }

        if (! Schema::hasTable('points_log')) {
            Schema::create('points_log', function (Blueprint $table) {
                $table->bigIncrements('id');
                $table->unsignedInteger('user_id');
                $table->integer('amount');
                $table->integer('balance_after');
                $table->string('type', 20);
                $table->unsignedInteger('ref_id')->default(0);
                $table->string('note')->default('');
                $table->timestamp('created_at')->nullable();
                $table->index(['user_id', 'created_at']);
            });
        }

        if (! Schema::hasTable('checkins')) {
            Schema::create('checkins', function (Blueprint $table) {
                $table->bigIncrements('id');
                $table->unsignedInteger('user_id');
                $table->date('date');
                $table->integer('points');
                $table->timestamp('created_at')->nullable();
                $table->unique(['user_id', 'date']);
            });
        }
    }

    public function down(): void
    {
        Schema::dropIfExists('checkins');
        Schema::dropIfExists('points_log');

        if (Schema::hasColumn('users', 'points')) {
            Schema::table('users', function (Blueprint $table) {
                $table->dropColumn('points');
            });
        }
    }
};

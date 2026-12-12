<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

/** 邀请 + 任务：invite_code / invites / tasks / task_claims，幂等 */
return new class extends Migration
{
    public function up(): void
    {
        if (! Schema::hasColumn('users', 'invite_code')) {
            Schema::table('users', function (Blueprint $table) {
                $table->string('invite_code', 12)->nullable()->unique()->after('points');
            });
        }

        if (! Schema::hasTable('invites')) {
            Schema::create('invites', function (Blueprint $table) {
                $table->bigIncrements('id');
                $table->unsignedInteger('inviter_id');
                $table->unsignedInteger('invitee_id')->unique();
                $table->string('code', 12);
                $table->integer('inviter_points')->default(0);
                $table->integer('invitee_points')->default(0);
                $table->string('ip', 45)->default('');
                $table->timestamp('created_at')->nullable();
                $table->index(['inviter_id', 'created_at']);
                $table->index(['ip', 'created_at']);
            });
        }

        if (! Schema::hasTable('tasks')) {
            Schema::create('tasks', function (Blueprint $table) {
                $table->increments('id');
                $table->string('key', 40)->unique();
                $table->string('name', 60);
                $table->string('description')->default('');
                $table->integer('points')->default(0);
                $table->integer('daily_limit')->default(1);
                $table->string('condition_type', 20)->default('manual');
                $table->integer('condition_value')->default(0);
                $table->boolean('enabled')->default(true);
                $table->integer('sort_order')->default(0);
                $table->timestamp('created_at')->nullable();
            });
        }

        if (! Schema::hasTable('task_claims')) {
            Schema::create('task_claims', function (Blueprint $table) {
                $table->bigIncrements('id');
                $table->unsignedInteger('user_id');
                $table->string('task_key', 40);
                $table->date('date');
                $table->integer('points');
                $table->unsignedInteger('ref_id')->default(0);
                $table->timestamp('created_at')->nullable();
                $table->index(['user_id', 'task_key', 'date']);
            });
        }

        $now = now();
        foreach ([
            ['key' => 'checkin', 'name' => '每日签到', 'description' => '完成当天签到后领取', 'points' => 10, 'daily_limit' => 1, 'condition_type' => 'checkin', 'condition_value' => 1, 'sort_order' => 10],
            ['key' => 'invite_1', 'name' => '邀请 1 位好友', 'description' => '成功邀请 1 位好友后领取（仅一次）', 'points' => 50, 'daily_limit' => 0, 'condition_type' => 'invite', 'condition_value' => 1, 'sort_order' => 20],
            ['key' => 'first_comment', 'name' => '首次评论', 'description' => '发布第一条评论后领取（仅一次）', 'points' => 20, 'daily_limit' => 0, 'condition_type' => 'comment', 'condition_value' => 1, 'sort_order' => 30],
        ] as $task) {
            DB::table('tasks')->updateOrInsert(
                ['key' => $task['key']],
                $task + ['enabled' => 1, 'created_at' => $now]
            );
        }
    }

    public function down(): void
    {
        Schema::dropIfExists('task_claims');
        Schema::dropIfExists('tasks');
        Schema::dropIfExists('invites');

        if (Schema::hasColumn('users', 'invite_code')) {
            Schema::table('users', function (Blueprint $table) {
                $table->dropUnique(['invite_code']);
                $table->dropColumn('invite_code');
            });
        }
    }
};

<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

/**
 * 本地 dev 库与线上 flfxk users 表对齐（原型只需要后台登录相关列）。
 */
return new class extends Migration
{
    public function up(): void
    {
        if (Schema::hasTable('users')) {
            return;
        }

        Schema::create('users', function (Blueprint $table) {
            $table->increments('id');
            $table->string('username', 50)->unique();
            $table->string('password');
            $table->string('nickname', 50)->default('');
            $table->string('email', 120)->nullable();
            $table->boolean('email_verified')->default(false);
            $table->string('avatar')->default('');
            $table->string('bio')->default('');
            $table->string('role', 20)->default('user');
            $table->string('token', 64)->nullable();
            $table->boolean('is_active')->default(true);
            $table->timestamp('created_at')->nullable();
            $table->timestamp('last_login_at')->nullable();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('users');
    }
};

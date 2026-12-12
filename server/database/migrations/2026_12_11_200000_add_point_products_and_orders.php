<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

/** 积分商品 + 订单（易支付） */
return new class extends Migration
{
    public function up(): void
    {
        if (! Schema::hasTable('point_products')) {
            Schema::create('point_products', function (Blueprint $table) {
                $table->increments('id');
                $table->string('name', 80);
                $table->string('kind', 20)->default('points_pack');
                $table->integer('points')->default(0);
                $table->integer('quota')->default(0);
                $table->integer('price_cents')->default(0);
                $table->boolean('enabled')->default(true);
                $table->integer('sort_order')->default(0);
                $table->string('description')->default('');
                $table->timestamp('created_at')->nullable();
            });
        }

        if (! Schema::hasTable('orders')) {
            Schema::create('orders', function (Blueprint $table) {
                $table->bigIncrements('id');
                $table->string('order_no', 32)->unique();
                $table->unsignedInteger('user_id');
                $table->unsignedInteger('product_id');
                $table->integer('points')->default(0);
                $table->integer('quota')->default(0);
                $table->integer('money_cents')->default(0);
                $table->string('pay_type', 20)->default('alipay');
                $table->string('status', 20)->default('pending');
                $table->string('trade_no', 64)->nullable();
                $table->timestamp('paid_at')->nullable();
                $table->timestamp('created_at')->nullable();
                $table->index(['user_id', 'created_at']);
            });
        }
    }

    public function down(): void
    {
        Schema::dropIfExists('orders');
        Schema::dropIfExists('point_products');
    }
};

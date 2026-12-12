<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

/** 订单快照商品名：自定义充值/商品删除后仍能显示 */
return new class extends Migration
{
    public function up(): void
    {
        if (! Schema::hasColumn('orders', 'product_name')) {
            Schema::table('orders', function (Blueprint $table) {
                $table->string('product_name', 80)->default('')->after('product_id');
            });
        }

        DB::table('orders')->where('product_name', '')->orderBy('id')->chunkById(500, function ($orders) {
            foreach ($orders as $order) {
                $name = DB::table('point_products')->where('id', $order->product_id)->value('name');
                if ($name) {
                    DB::table('orders')->where('id', $order->id)->update(['product_name' => $name]);
                }
            }
        });
    }

    public function down(): void
    {
        if (Schema::hasColumn('orders', 'product_name')) {
            Schema::table('orders', function (Blueprint $table) {
                $table->dropColumn('product_name');
            });
        }
    }
};

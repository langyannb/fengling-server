<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

/** 订单支付二维码/跳转地址（API 支付返回） */
return new class extends Migration
{
    public function up(): void
    {
        if (! Schema::hasColumn('orders', 'pay_qr')) {
            Schema::table('orders', function (Blueprint $table) {
                $table->text('pay_qr')->nullable()->after('trade_no');
            });
        }

        if (! Schema::hasColumn('orders', 'pay_url')) {
            Schema::table('orders', function (Blueprint $table) {
                $table->string('pay_url', 500)->default('')->after('pay_qr');
            });
        }
    }

    public function down(): void
    {
        if (Schema::hasColumn('orders', 'pay_url')) {
            Schema::table('orders', function (Blueprint $table) {
                $table->dropColumn('pay_url');
            });
        }

        if (Schema::hasColumn('orders', 'pay_qr')) {
            Schema::table('orders', function (Blueprint $table) {
                $table->dropColumn('pay_qr');
            });
        }
    }
};

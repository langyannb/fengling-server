<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\Setting;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class ProductController extends Controller
{
    use ApiResponse;

    public function index()
    {
        $items = DB::table('point_products')
            ->where('enabled', 1)
            ->orderBy('sort_order')
            ->orderBy('id')
            ->get()
            ->map(fn ($row) => [
                'id' => (int) $row->id,
                'name' => (string) $row->name,
                'kind' => (string) $row->kind,
                'points' => (int) $row->points,
                'quota' => (int) $row->quota,
                'price_cents' => (int) $row->price_cents,
                'price' => number_format($row->price_cents / 100, 2, '.', ''),
                'description' => (string) $row->description,
            ]);

        return $this->ok(['items' => $items]);
    }

    public function exchange(Request $request)
    {
        $data = $request->validate([
            'product_id' => ['required', 'integer', 'exists:point_products,id'],
        ]);

        $user = $request->attributes->get('user');

        $result = DB::transaction(function () use ($user, $data) {
            $row = DB::table('users')->where('id', $user->id)->lockForUpdate()->first();
            $product = DB::table('point_products')->where('id', $data['product_id'])->where('enabled', 1)->first();

            if (! $product || $product->kind !== 'exchange_quota') {
                return ['error' => '兑换商品不存在或已下架'];
            }

            $cost = max(0, (int) $product->points);
            $quota = max(0, (int) $product->quota);

            if ($quota <= 0) {
                return ['error' => '该商品未配置兑换次数'];
            }

            if ((int) $row->points < $cost) {
                return ['error' => '积分不足'];
            }

            $balance = (int) $row->points - $cost;
            $currentQuota = (int) $row->lottery_quota;
            if ($currentQuota < 0) {
                $currentQuota = (int) (Setting::getJson('lottery_config')['per_user_limit'] ?? 1);
            }
            $lotteryQuota = $currentQuota + $quota;
            DB::table('users')->where('id', $row->id)->update([
                'points' => $balance,
                'lottery_quota' => $lotteryQuota,
            ]);
            DB::table('points_log')->insert([
                'user_id' => $row->id,
                'amount' => -$cost,
                'balance_after' => $balance,
                'type' => 'exchange',
                'ref_id' => (int) $product->id,
                'note' => '兑换：'.$product->name.'（抽奖 +'.$quota.'）',
                'created_at' => now(),
            ]);

            return [
                'product_id' => (int) $product->id,
                'cost' => $cost,
                'quota' => $quota,
                'balance' => $balance,
                'lottery_quota' => $lotteryQuota,
            ];
        });

        if (isset($result['error'])) {
            return $this->fail($result['error']);
        }

        return $this->ok($result);
    }
}

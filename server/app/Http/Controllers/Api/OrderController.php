<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Support\Epay;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class OrderController extends Controller
{
    use ApiResponse;

    public function store(Request $request)
    {
        $data = $request->validate([
            'product_id' => ['required', 'integer', 'exists:point_products,id'],
            'pay_type' => ['required', 'string', 'in:alipay,wxpay'],
        ]);

        $config = Epay::config();

        if (! $config['enabled'] || $config['key'] === '') {
            return $this->fail('支付未配置');
        }

        if (! in_array($data['pay_type'], $config['methods'], true)) {
            return $this->fail('不支持该支付方式');
        }

        $product = DB::table('point_products')->where('id', $data['product_id'])->where('enabled', 1)->first();

        if (! $product || $product->kind !== 'points_pack') {
            return $this->fail('积分包不存在或已下架');
        }

        if ((int) $product->price_cents <= 0 || (int) $product->points <= 0) {
            return $this->fail('商品价格或积分未配置');
        }

        $user = $request->attributes->get('user');

        do {
            $orderNo = 'P'.date('YmdHis').strtoupper(bin2hex(random_bytes(3)));
        } while (DB::table('orders')->where('order_no', $orderNo)->exists());

        $id = DB::table('orders')->insertGetId([
            'order_no' => $orderNo,
            'user_id' => $user->id,
            'product_id' => $product->id,
            'points' => (int) $product->points,
            'quota' => 0,
            'money_cents' => (int) $product->price_cents,
            'pay_type' => $data['pay_type'],
            'status' => 'pending',
            'trade_no' => null,
            'paid_at' => null,
            'created_at' => now(),
        ]);

        $order = DB::table('orders')->where('id', $id)->first();
        $params = Epay::submitParams($order, (string) $product->name, $data['pay_type']);

        return $this->ok([
            'order_no' => $orderNo,
            'money' => number_format($product->price_cents / 100, 2, '.', ''),
            'points' => (int) $product->points,
            'pay_url' => $config['gateway'],
            'method' => 'POST',
            'params' => $params,
        ]);
    }

    public function show(Request $request, string $orderNo)
    {
        $user = $request->attributes->get('user');
        $order = DB::table('orders as o')
            ->leftJoin('point_products as p', 'p.id', '=', 'o.product_id')
            ->select(['o.*', 'p.name as product_name'])
            ->where('o.order_no', $orderNo)
            ->where('o.user_id', $user->id)
            ->first();

        if (! $order) {
            return $this->fail('订单不存在', 404);
        }

        return $this->ok($this->formatOrder($order));
    }

    public function index(Request $request)
    {
        $user = $request->attributes->get('user');
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('orders as o')
            ->leftJoin('point_products as p', 'p.id', '=', 'o.product_id')
            ->where('o.user_id', $user->id);
        $total = (clone $query)->count();
        $items = $query
            ->select(['o.*', 'p.name as product_name'])
            ->orderByDesc('o.id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn ($row) => $this->formatOrder($row));

        return $this->ok(['items' => $items, 'total' => $total, 'page' => $page, 'pageSize' => $pageSize]);
    }

    private function formatOrder(object $order): array
    {
        return [
            'order_no' => (string) $order->order_no,
            'product_id' => (int) $order->product_id,
            'product_name' => (string) ($order->product_name ?? ''),
            'points' => (int) $order->points,
            'money' => number_format($order->money_cents / 100, 2, '.', ''),
            'pay_type' => (string) $order->pay_type,
            'status' => (string) $order->status,
            'trade_no' => (string) ($order->trade_no ?? ''),
            'paid_at' => (string) ($order->paid_at ?? ''),
            'created_at' => (string) $order->created_at,
        ];
    }
}

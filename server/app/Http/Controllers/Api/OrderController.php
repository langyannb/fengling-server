<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Support\Epay;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;

class OrderController extends Controller
{
    use ApiResponse;

    public function store(Request $request)
    {
        $data = $request->validate([
            'product_id' => ['nullable', 'integer'],
            'amount_cents' => ['nullable', 'integer', 'min:1'],
            'pay_type' => ['required', 'string', 'in:alipay,wxpay'],
        ]);

        $config = Epay::config();

        if (! $config['enabled'] || $config['key'] === '') {
            return $this->fail('支付未配置');
        }

        if (! in_array($data['pay_type'], $config['methods'], true)) {
            return $this->fail('不支持该支付方式');
        }

        $hasProduct = ! empty($data['product_id']);
        $hasAmount = array_key_exists('amount_cents', $data) && $data['amount_cents'] !== null;

        if ($hasProduct === $hasAmount) {
            return $this->fail('商品和自定义金额二选一');
        }

        if ($hasProduct) {
            $product = DB::table('point_products')->where('id', $data['product_id'])->where('enabled', 1)->first();

            if (! $product || $product->kind !== 'points_pack') {
                return $this->fail('积分包不存在或已下架');
            }

            if ((int) $product->price_cents <= 0 || (int) $product->points <= 0) {
                return $this->fail('商品价格或积分未配置');
            }

            $productId = (int) $product->id;
            $productName = (string) $product->name;
            $points = (int) $product->points;
            $moneyCents = (int) $product->price_cents;
        } else {
            if (! $config['allow_custom_amount']) {
                return $this->fail('暂不支持自定义金额');
            }

            $moneyCents = (int) $data['amount_cents'];

            if ($moneyCents < $config['min_amount_cents'] || $moneyCents > $config['max_amount_cents']) {
                return $this->fail('金额需在 ¥'.number_format($config['min_amount_cents'] / 100, 2).' - ¥'.number_format($config['max_amount_cents'] / 100, 2).' 之间');
            }

            $perYuan = max(1, (int) \App\Support\Settings::get('points.per_yuan', 100));
            $points = (int) round($moneyCents * $perYuan / 100);

            if ($points <= 0) {
                return $this->fail('金额太小，积分不足 1');
            }

            $productId = 0;
            $productName = '自定义充值 ¥'.number_format($moneyCents / 100, 2, '.', '');
        }

        $user = $request->attributes->get('user');

        do {
            $orderNo = 'P'.date('YmdHis').strtoupper(bin2hex(random_bytes(3)));
        } while (DB::table('orders')->where('order_no', $orderNo)->exists());

        $id = DB::table('orders')->insertGetId([
            'order_no' => $orderNo,
            'user_id' => $user->id,
            'product_id' => $productId,
            'product_name' => $productName,
            'points' => $points,
            'quota' => 0,
            'money_cents' => $moneyCents,
            'pay_type' => $data['pay_type'],
            'status' => 'pending',
            'trade_no' => null,
            'paid_at' => null,
            'created_at' => now(),
        ]);

        $order = DB::table('orders')->where('id', $id)->first();
        $mode = $config['mode'] === 'submit' ? 'submit' : 'api';
        $qr = '';
        $payUrl = '';
        $params = [];

        if ($mode === 'api') {
            $apiParams = Epay::apiParams($order, $productName, $data['pay_type'], (string) $request->ip());
            $response = Http::asForm()->timeout(15)->post(Epay::apiUrl(), $apiParams);

            if (! $response->successful()) {
                return $this->fail('支付网关请求失败');
            }

            $json = $response->json();

            if (! is_array($json) || (int) ($json['code'] ?? 0) !== 1) {
                return $this->fail((string) ($json['msg'] ?? '支付网关返回失败'));
            }

            $qr = (string) ($json['qrcode'] ?? '');
            $payUrl = (string) ($json['payurl'] ?? '');
            if ($payUrl === '') {
                $payUrl = (string) ($json['urlscheme'] ?? '');
            }

            if ($qr === '' && $payUrl === '') {
                return $this->fail('支付网关未返回二维码或跳转地址');
            }
        } else {
            $params = Epay::submitParams($order, $productName, $data['pay_type']);
            $payUrl = (string) $config['gateway'];
        }

        DB::table('orders')->where('id', $id)->update([
            'pay_qr' => $qr,
            'pay_url' => $payUrl,
        ]);

        return $this->ok([
            'order_no' => $orderNo,
            'money' => number_format($moneyCents / 100, 2, '.', ''),
            'points' => $points,
            'mode' => $mode,
            'qr' => $qr,
            'pay_url' => $payUrl,
            'method' => $mode === 'submit' ? 'POST' : 'QR',
            'params' => $params,
        ]);
    }

    public function show(Request $request, string $orderNo)
    {
        $user = $request->attributes->get('user');
        $order = DB::table('orders as o')
            ->select(['o.*'])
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

        $query = DB::table('orders as o')->where('o.user_id', $user->id);
        $total = (clone $query)->count();
        $items = $query
            ->select(['o.*'])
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
            'qr' => (string) ($order->pay_qr ?? ''),
            'pay_url' => (string) ($order->pay_url ?? ''),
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

<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminOrderController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));
        $status = (string) $request->query('status', '');

        $query = DB::table('orders as o')
            ->leftJoin('users as u', 'u.id', '=', 'o.user_id')
            ->leftJoin('point_products as p', 'p.id', '=', 'o.product_id');

        if (in_array($status, ['pending', 'paid', 'failed', 'closed'], true)) {
            $query->where('o.status', $status);
        }

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('o.order_no', 'like', "%{$keyword}%")
                    ->orWhere('o.trade_no', 'like', "%{$keyword}%")
                    ->orWhere('u.username', 'like', "%{$keyword}%")
                    ->orWhere('u.nickname', 'like', "%{$keyword}%");
            });
        }

        $total = (clone $query)->count();
        $items = $query
            ->select([
                'o.*', 'u.username', 'u.nickname', 'p.name as product_name',
            ])
            ->orderByDesc('o.id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn ($row) => $this->format($row));

        return $this->ok(['items' => $items, 'total' => $total, 'page' => $page, 'pageSize' => $pageSize]);
    }

    public function fulfill(string $orderNo)
    {
        $order = DB::table('orders')->where('order_no', $orderNo)->first();

        if (! $order) {
            return $this->fail('订单不存在', 404);
        }

        if ($order->status === 'paid') {
            return $this->ok($this->formatOrder($orderNo));
        }

        if ($order->status !== 'pending') {
            return $this->fail('只有待支付订单可以补单');
        }

        DB::transaction(function () use ($order) {
            $locked = DB::table('orders')->where('id', $order->id)->lockForUpdate()->first();

            if ($locked->status !== 'pending') {
                return;
            }

            $user = DB::table('users')->where('id', $locked->user_id)->lockForUpdate()->first();
            $balance = (int) $user->points + (int) $locked->points;

            DB::table('orders')->where('id', $locked->id)->update([
                'status' => 'paid',
                'trade_no' => 'ADMIN-'.now()->format('YmdHis'),
                'paid_at' => now(),
            ]);
            DB::table('users')->where('id', $user->id)->update(['points' => $balance]);
            DB::table('points_log')->insert([
                'user_id' => $user->id,
                'amount' => (int) $locked->points,
                'balance_after' => $balance,
                'type' => 'purchase',
                'ref_id' => (int) $locked->id,
                'note' => '后台补单（'.$locked->order_no.'）',
                'created_at' => now(),
            ]);
        });

        return $this->ok($this->formatOrder($orderNo));
    }

    public function close(string $orderNo)
    {
        $order = DB::table('orders')->where('order_no', $orderNo)->first();

        if (! $order) {
            return $this->fail('订单不存在', 404);
        }

        if ($order->status !== 'pending') {
            return $this->fail('只有待支付订单可以关闭');
        }

        DB::table('orders')->where('id', $order->id)->update(['status' => 'closed']);

        return $this->ok($this->formatOrder($orderNo));
    }

    private function formatOrder(string $orderNo): array
    {
        $row = DB::table('orders as o')
            ->leftJoin('users as u', 'u.id', '=', 'o.user_id')
            ->leftJoin('point_products as p', 'p.id', '=', 'o.product_id')
            ->select(['o.*', 'u.username', 'u.nickname', 'p.name as product_name'])
            ->where('o.order_no', $orderNo)
            ->first();

        return $this->format($row);
    }

    private function format(object $row): array
    {
        return [
            'order_no' => (string) $row->order_no,
            'user_id' => (int) $row->user_id,
            'user_name' => (string) ($row->nickname ?: $row->username),
            'username' => (string) ($row->username ?? ''),
            'product_id' => (int) $row->product_id,
            'product_name' => (string) ($row->product_name ?? ''),
            'points' => (int) $row->points,
            'money' => number_format($row->money_cents / 100, 2, '.', ''),
            'money_cents' => (int) $row->money_cents,
            'pay_type' => (string) $row->pay_type,
            'status' => (string) $row->status,
            'trade_no' => (string) ($row->trade_no ?? ''),
            'paid_at' => (string) ($row->paid_at ?? ''),
            'created_at' => (string) $row->created_at,
        ];
    }
}

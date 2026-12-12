<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Support\Epay;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Log;

class PaymentController extends Controller
{
    public function notify(Request $request)
    {
        $params = $request->all();
        $config = Epay::config();

        if (! Epay::verify($params, $config['key'])) {
            Log::warning('epay notify sign failed', ['order' => $params['out_trade_no'] ?? '']);

            return $this->text('fail');
        }

        if ((string) ($params['pid'] ?? '') !== $config['pid']) {
            Log::warning('epay notify pid mismatch', ['order' => $params['out_trade_no'] ?? '']);

            return $this->text('fail');
        }

        if (($params['trade_status'] ?? '') !== 'TRADE_SUCCESS') {
            return $this->text('fail');
        }

        $order = DB::table('orders')->where('order_no', (string) ($params['out_trade_no'] ?? ''))->first();

        if (! $order) {
            Log::warning('epay notify order missing', ['order' => $params['out_trade_no'] ?? '']);

            return $this->text('fail');
        }

        $paidCents = (int) round(((float) ($params['money'] ?? 0)) * 100);

        if ($paidCents !== (int) $order->money_cents) {
            Log::warning('epay notify money mismatch', ['order' => $order->order_no, 'money' => $params['money'] ?? '']);

            return $this->text('fail');
        }

        if ($order->status === 'paid') {
            return $this->text('success');
        }

        if ($order->status !== 'pending') {
            return $this->text('fail');
        }

        $result = DB::transaction(function () use ($order, $params) {
            $locked = DB::table('orders')->where('id', $order->id)->lockForUpdate()->first();

            if ($locked->status === 'paid') {
                return true;
            }

            if ($locked->status !== 'pending') {
                return false;
            }

            $user = DB::table('users')->where('id', $locked->user_id)->lockForUpdate()->first();
            $balance = (int) $user->points + (int) $locked->points;

            DB::table('orders')->where('id', $locked->id)->update([
                'status' => 'paid',
                'trade_no' => (string) ($params['trade_no'] ?? ''),
                'paid_at' => now(),
            ]);
            DB::table('users')->where('id', $user->id)->update(['points' => $balance]);
            DB::table('points_log')->insert([
                'user_id' => $user->id,
                'amount' => (int) $locked->points,
                'balance_after' => $balance,
                'type' => 'purchase',
                'ref_id' => (int) $locked->id,
                'note' => '购买积分包（'.$locked->order_no.'）',
                'created_at' => now(),
            ]);

            return true;
        });

        return $this->text($result ? 'success' : 'fail');
    }

    private function text(string $body)
    {
        return response($body, 200)->header('Content-Type', 'text/plain; charset=utf-8');
    }
}

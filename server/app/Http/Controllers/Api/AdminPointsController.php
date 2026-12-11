<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminPointsController extends Controller
{
    use ApiResponse;

    private const TYPES = ['checkin', 'invite', 'task', 'admin', 'exchange', 'purchase'];

    public function users(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('users')
            ->select(['id', 'username', 'nickname', 'points', 'created_at'])
            ->selectSub(
                DB::table('checkins')->selectRaw('count(*)')->whereColumn('checkins.user_id', 'users.id'),
                'checkin_count'
            )
            ->selectSub(
                DB::table('points_log')->selectRaw('count(*)')->whereColumn('points_log.user_id', 'users.id')
                    ->where('points_log.type', 'invite'),
                'invite_count'
            );

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('username', 'like', "%{$keyword}%")
                    ->orWhere('nickname', 'like', "%{$keyword}%");

                if (ctype_digit($keyword)) {
                    $q->orWhere('id', (int) $keyword);
                }
            });
        }

        $total = (clone $query)->count();

        $items = $query->orderByDesc('id')->forPage($page, $pageSize)->get()->map(fn ($row) => [
            'id' => (int) $row->id,
            'username' => (string) ($row->username ?? ''),
            'nickname' => (string) ($row->nickname ?? ''),
            'points' => (int) $row->points,
            'checkin_count' => (int) $row->checkin_count,
            'invite_count' => (int) $row->invite_count,
            'created_at' => (string) ($row->created_at ?? ''),
        ]);

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function adjust(Request $request)
    {
        $data = $request->validate([
            'user_id' => ['required', 'integer', 'exists:users,id'],
            'amount' => ['required', 'integer', 'not_in:0', 'min:-1000000', 'max:1000000'],
            'reason' => ['required', 'string', 'max:100'],
        ]);

        $result = DB::transaction(function () use ($data) {
            $user = DB::table('users')->where('id', $data['user_id'])->lockForUpdate()->first();

            if (! $user) {
                return ['error' => '用户不存在'];
            }

            $balance = (int) $user->points + (int) $data['amount'];

            if ($balance < 0) {
                return ['error' => '调整后积分不能为负数'];
            }

            DB::table('users')->where('id', $user->id)->update(['points' => $balance]);
            DB::table('points_log')->insert([
                'user_id' => $user->id,
                'amount' => (int) $data['amount'],
                'balance_after' => $balance,
                'type' => 'admin',
                'ref_id' => 0,
                'note' => trim($data['reason']),
                'created_at' => now(),
            ]);

            return [
                'user_id' => (int) $user->id,
                'amount' => (int) $data['amount'],
                'balance' => $balance,
            ];
        });

        if (isset($result['error'])) {
            return $this->fail($result['error']);
        }

        return $this->ok($result);
    }

    public function logs(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));
        $type = (string) $request->query('type', '');
        $userId = (int) $request->query('user_id', 0);

        $query = DB::table('points_log as l')->leftJoin('users as u', 'u.id', '=', 'l.user_id');

        if ($userId > 0) {
            $query->where('l.user_id', $userId);
        }

        if (in_array($type, self::TYPES, true)) {
            $query->where('l.type', $type);
        }

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('l.note', 'like', "%{$keyword}%")
                    ->orWhere('u.username', 'like', "%{$keyword}%")
                    ->orWhere('u.nickname', 'like', "%{$keyword}%");

                if (ctype_digit($keyword)) {
                    $q->orWhere('l.user_id', (int) $keyword);
                }
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'l.id', 'l.user_id', 'l.amount', 'l.balance_after', 'l.type', 'l.ref_id', 'l.note', 'l.created_at',
                'u.username', 'u.nickname',
            ])
            ->orderByDesc('l.id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
            'types' => self::TYPES,
        ]);
    }
}

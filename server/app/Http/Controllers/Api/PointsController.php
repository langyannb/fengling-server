<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Support\Settings;
use Carbon\Carbon;
use Illuminate\Database\QueryException;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class PointsController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $user = $request->attributes->get('user');
        $today = now()->toDateString();
        $checked = DB::table('checkins')->where('user_id', $user->id)->where('date', $today)->exists();
        $rules = $this->rules();
        $current = $this->currentStreak((int) $user->id, $today);
        $nextStreak = $checked ? $current : $this->streakEndingOn((int) $user->id, now()->subDay()->toDateString()) + 1;

        $todayPoints = $checked
            ? (int) DB::table('checkins')->where('user_id', $user->id)->where('date', $today)->value('points')
            : $this->pointsFor($nextStreak, $rules);

        return $this->ok([
            'balance' => (int) DB::table('users')->where('id', $user->id)->value('points'),
            'checked_in_today' => $checked,
            'streak' => $current,
            'today_points' => $todayPoints,
            'next_streak' => $nextStreak,
            'rules' => $rules,
        ]);
    }

    public function checkin(Request $request)
    {
        $user = $request->attributes->get('user');
        $rules = $this->rules();

        if (! $rules['enabled']) {
            return $this->fail('签到功能未开启');
        }

        $today = now()->toDateString();

        try {
            $result = DB::transaction(function () use ($user, $today, $rules) {
                // 锁用户行，串行化同一用户的签到
                $row = DB::table('users')->where('id', $user->id)->lockForUpdate()->first();

                if (DB::table('checkins')->where('user_id', $user->id)->where('date', $today)->exists()) {
                    return null;
                }

                $streak = $this->streakEndingOn((int) $user->id, now()->subDay()->toDateString()) + 1;
                $earned = $this->pointsFor($streak, $rules);
                $checkinId = DB::table('checkins')->insertGetId([
                    'user_id' => $user->id,
                    'date' => $today,
                    'points' => $earned,
                    'created_at' => now(),
                ]);

                $balance = (int) $row->points + $earned;
                DB::table('users')->where('id', $user->id)->update(['points' => $balance]);
                DB::table('points_log')->insert([
                    'user_id' => $user->id,
                    'amount' => $earned,
                    'balance_after' => $balance,
                    'type' => 'checkin',
                    'ref_id' => $checkinId,
                    'note' => $streak > 1 ? "连续签到 {$streak} 天" : '签到',
                    'created_at' => now(),
                ]);

                return [
                    'earned' => $earned,
                    'balance' => $balance,
                    'streak' => $streak,
                    'checked_in_today' => true,
                ];
            });
        } catch (QueryException $e) {
            // 唯一键兜底：并发请求撞车
            return $this->fail('今天已经签到过了');
        }

        if ($result === null) {
            return $this->fail('今天已经签到过了');
        }

        return $this->ok($result);
    }

    public function logs(Request $request)
    {
        $user = $request->attributes->get('user');
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('points_log')->where('user_id', $user->id);
        $total = (clone $query)->count();
        $items = $query
            ->orderByDesc('id')
            ->forPage($page, $pageSize)
            ->get(['id', 'amount', 'balance_after', 'type', 'ref_id', 'note', 'created_at']);

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    private function rules(): array
    {
        return [
            'enabled' => (bool) Settings::get('points.checkin_enabled', true),
            'checkin_base' => max(0, (int) Settings::get('points.checkin_base', 10)),
            'checkin_streak_bonus' => max(0, (int) Settings::get('points.checkin_streak_bonus', 2)),
            'checkin_max_bonus' => max(0, (int) Settings::get('points.checkin_max_bonus', 50)),
        ];
    }

    private function pointsFor(int $streak, array $rules): int
    {
        $bonus = min(max(0, ($streak - 1) * $rules['checkin_streak_bonus']), $rules['checkin_max_bonus']);

        return $rules['checkin_base'] + $bonus;
    }

    private function currentStreak(int $userId, string $today): int
    {
        if (DB::table('checkins')->where('user_id', $userId)->where('date', $today)->exists()) {
            return $this->streakEndingOn($userId, $today);
        }

        return $this->streakEndingOn($userId, Carbon::parse($today)->subDay()->toDateString());
    }

    private function streakEndingOn(int $userId, string $date): int
    {
        $dates = DB::table('checkins')
            ->where('user_id', $userId)
            ->where('date', '<=', $date)
            ->orderByDesc('date')
            ->limit(400)
            ->pluck('date')
            ->mapWithKeys(fn ($value) => [(string) $value => true])
            ->all();

        $count = 0;
        $cursor = $date;

        while (isset($dates[$cursor])) {
            $count++;
            $cursor = Carbon::parse($cursor)->subDay()->toDateString();
        }

        return $count;
    }
}

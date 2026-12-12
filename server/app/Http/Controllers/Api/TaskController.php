<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class TaskController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $user = $request->attributes->get('user');
        $today = now()->toDateString();
        $tasks = DB::table('tasks')->where('enabled', 1)->orderBy('sort_order')->orderBy('id')->get();

        $items = $tasks->map(function ($task) use ($user, $today) {
            $todayCount = DB::table('task_claims')
                ->where('user_id', $user->id)
                ->where('task_key', $task->key)
                ->where('date', $today)
                ->count();
            $totalCount = DB::table('task_claims')
                ->where('user_id', $user->id)
                ->where('task_key', $task->key)
                ->count();
            $dailyLimit = (int) $task->daily_limit;
            $claimed = $dailyLimit > 0 ? $todayCount >= $dailyLimit : $totalCount > 0;
            $completed = $this->conditionMet($task, (int) $user->id, $today);

            return [
                'key' => (string) $task->key,
                'name' => (string) $task->name,
                'description' => (string) $task->description,
                'points' => (int) $task->points,
                'daily_limit' => $dailyLimit,
                'condition_type' => (string) $task->condition_type,
                'condition_value' => (int) $task->condition_value,
                'completed' => $completed,
                'claimed' => $claimed,
                'claimable' => $completed && ! $claimed,
            ];
        });

        return $this->ok([
            'items' => $items,
            'balance' => (int) DB::table('users')->where('id', $user->id)->value('points'),
        ]);
    }

    public function claim(Request $request, string $key)
    {
        $user = $request->attributes->get('user');
        $today = now()->toDateString();

        $result = DB::transaction(function () use ($user, $key, $today) {
            $row = DB::table('users')->where('id', $user->id)->lockForUpdate()->first();
            $task = DB::table('tasks')->where('key', $key)->where('enabled', 1)->first();

            if (! $task) {
                return ['error' => '任务不存在或已停用'];
            }

            if (! $this->conditionMet($task, (int) $user->id, $today)) {
                return ['error' => '任务条件未完成'];
            }

            $dailyLimit = (int) $task->daily_limit;
            $todayCount = DB::table('task_claims')
                ->where('user_id', $user->id)
                ->where('task_key', $key)
                ->where('date', $today)
                ->count();

            if ($dailyLimit > 0 && $todayCount >= $dailyLimit) {
                return ['error' => '今天的奖励已经领取过了'];
            }

            if ($dailyLimit === 0 && DB::table('task_claims')->where('user_id', $user->id)->where('task_key', $key)->exists()) {
                return ['error' => '该任务只能领取一次'];
            }

            $claimId = DB::table('task_claims')->insertGetId([
                'user_id' => $user->id,
                'task_key' => $key,
                'date' => $today,
                'points' => (int) $task->points,
                'ref_id' => 0,
                'created_at' => now(),
            ]);

            $balance = (int) $row->points + (int) $task->points;
            DB::table('users')->where('id', $user->id)->update(['points' => $balance]);
            DB::table('points_log')->insert([
                'user_id' => $user->id,
                'amount' => (int) $task->points,
                'balance_after' => $balance,
                'type' => 'task',
                'ref_id' => $claimId,
                'note' => '任务：'.$task->name,
                'created_at' => now(),
            ]);

            return [
                'key' => $key,
                'earned' => (int) $task->points,
                'balance' => $balance,
            ];
        });

        if (isset($result['error'])) {
            return $this->fail($result['error']);
        }

        return $this->ok($result);
    }

    private function conditionMet(object $task, int $userId, string $today): bool
    {
        $need = max(0, (int) $task->condition_value);

        return match ($task->condition_type) {
            'checkin' => DB::table('checkins')->where('user_id', $userId)->where('date', $today)->exists(),
            'invite' => DB::table('invites')->where('inviter_id', $userId)->count() >= max(1, $need),
            'comment' => DB::table('app_comments')->where('user_id', $userId)->where('is_deleted', 0)->count() >= max(1, $need),
            'manual' => true,
            default => false,
        };
    }
}

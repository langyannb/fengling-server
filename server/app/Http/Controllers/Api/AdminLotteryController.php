<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\Setting;
use App\Support\Settings;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\Rule;

class AdminLotteryController extends Controller
{
    use ApiResponse;

    public function config()
    {
        return $this->ok($this->formatConfig(Setting::getJson('lottery_config')));
    }

    public function updateConfig(Request $request)
    {
        $data = $request->validate([
            'enabled' => ['required', 'boolean'],
            'title' => ['required', 'string', 'max:50'],
            'content' => ['nullable', 'string', 'max:2000'],
            'per_user_limit' => ['nullable', 'integer', 'min:0', 'max:9999'],
            'daily_limit' => ['nullable', 'integer', 'min:0', 'max:999'],
            'week_limit' => ['nullable', 'integer', 'min:0', 'max:999'],
            'cooldown_seconds' => ['nullable', 'integer', 'min:0', 'max:86400'],
            'success_text' => ['nullable', 'string', 'max:200'],
            'empty_text' => ['nullable', 'string', 'max:200'],
            'show_stock' => ['nullable', 'boolean'],
        ]);

        // 客户端只读这些字段，其余抽奖配置保留原值
        $merged = array_merge(Setting::getJson('lottery_config'), $data);
        Setting::putJson('lottery_config', $merged);

        if (array_key_exists('show_stock', $data)) {
            Settings::setMany(['lottery' => ['show_stock' => (bool) $data['show_stock']]]);
        }

        return $this->ok($this->formatConfig($merged));
    }

    public function prizes()
    {
        $prizes = DB::table('lottery_prizes')->orderBy('sort_order')->orderBy('id')->get();

        $counts = DB::table('lottery_codes')
            ->selectRaw('prize_id, count(*) as total, sum(user_id > 0) as used')
            ->groupBy('prize_id')
            ->get()
            ->keyBy('prize_id');

        $draws = DB::table('lottery_draws')
            ->selectRaw('prize_id, count(*) as total')
            ->groupBy('prize_id')
            ->pluck('total', 'prize_id');

        return $this->ok($prizes->map(fn ($prize) => $this->formatPrize(
            $prize,
            $counts[$prize->id] ?? null,
            (int) ($draws[$prize->id] ?? 0)
        )));
    }

    public function storePrize(Request $request)
    {
        $data = $this->prizePayload($request);
        $data['created_at'] = now();

        $id = DB::table('lottery_prizes')->insertGetId($data);

        return $this->ok($this->prizeInfo($id));
    }

    public function updatePrize(Request $request, int $id)
    {
        if (! DB::table('lottery_prizes')->where('id', $id)->exists()) {
            return $this->fail('奖品不存在', 404);
        }

        DB::table('lottery_prizes')->where('id', $id)->update($this->prizePayload($request, $id));

        return $this->ok($this->prizeInfo($id));
    }

    public function deletePrize(int $id)
    {
        $prize = DB::table('lottery_prizes')->where('id', $id)->first();

        if (! $prize) {
            return $this->fail('奖品不存在', 404);
        }

        if (DB::table('lottery_draws')->where('prize_id', $id)->exists()) {
            return $this->fail('该奖品已有用户中奖, 不能删除');
        }

        $codes = DB::table('lottery_codes')->where('prize_id', $id)->count();

        DB::transaction(function () use ($id) {
            DB::table('lottery_codes')->where('prize_id', $id)->delete();
            DB::table('lottery_prizes')->where('id', $id)->delete();
        });

        return $this->ok(['deleted_codes' => $codes]);
    }

    public function codes(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('lottery_codes as c')
            ->leftJoin('lottery_prizes as p', 'p.id', '=', 'c.prize_id')
            ->leftJoin('users as u', 'u.id', '=', 'c.user_id');

        if ($prizeId = $request->query('prize_id')) {
            $query->where('c.prize_id', (int) $prizeId);
        }

        $used = $request->query('used');
        if ($used !== null && $used !== '') {
            $query->where('c.user_id', $used ? '>' : '=', 0);
        }

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where('c.code', 'like', "%{$keyword}%");
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'c.id', 'c.prize_id', 'c.code', 'c.user_id', 'c.used_at', 'c.created_at',
                'p.name as prize_name', 'p.card_type', 'u.username', 'u.nickname',
            ])
            ->orderByDesc('c.id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
            'unused' => DB::table('lottery_codes')->where('user_id', 0)->count(),
            'used' => DB::table('lottery_codes')->where('user_id', '>', 0)->count(),
        ]);
    }

    public function importCodes(Request $request)
    {
        $data = $request->validate([
            'prize_id' => ['required', 'integer', 'exists:lottery_prizes,id'],
            'codes' => ['required', 'string'],
        ]);

        $lines = preg_split('/\r\n|\r|\n/', $data['codes']);
        $seen = [];
        $invalid = 0;
        $duplicated = 0;

        foreach ($lines as $line) {
            $code = trim($line);
            if ($code === '') {
                continue;
            }
            if (! preg_match('/^[A-Za-z0-9_\-]{6,64}$/', $code)) {
                $invalid++;
                continue;
            }
            if (isset($seen[$code])) {
                $duplicated++;
                continue;
            }
            $seen[$code] = true;
        }

        $codes = array_keys($seen);
        $existing = [];

        foreach (array_chunk($codes, 500) as $chunk) {
            $existing = array_merge(
                $existing,
                DB::table('lottery_codes')->whereIn('code', $chunk)->pluck('code')->all()
            );
        }

        $new = array_values(array_diff($codes, $existing));
        $duplicated += count($existing);
        $inserted = 0;

        DB::transaction(function () use ($new, $data, &$inserted) {
            foreach (array_chunk($new, 500) as $chunk) {
                $rows = array_map(fn ($code) => [
                    'prize_id' => $data['prize_id'],
                    'code' => $code,
                    'user_id' => 0,
                    'created_at' => now(),
                ], $chunk);

                $inserted += DB::table('lottery_codes')->insertOrIgnore($rows);
            }
        });

        return $this->ok([
            'inserted' => $inserted,
            'duplicated' => $duplicated,
            'invalid' => $invalid,
            'total' => count($codes),
            'left' => DB::table('lottery_codes')
                ->where('prize_id', $data['prize_id'])
                ->where('user_id', 0)
                ->count(),
        ]);
    }

    public function clearCodes(Request $request)
    {
        $data = $request->validate([
            'prize_id' => ['nullable', 'integer'],
            'all' => ['nullable', 'boolean'],
        ]);

        if (! empty($data['all'])) {
            $deleted = DB::table('lottery_codes')->delete();

            return $this->ok(['deleted' => $deleted, 'scope' => 'all']);
        }

        $prizeId = (int) ($data['prize_id'] ?? 0);

        if ($prizeId <= 0) {
            return $this->fail('请选择奖品或勾选清空全部');
        }

        if (! DB::table('lottery_prizes')->where('id', $prizeId)->exists()) {
            return $this->fail('奖品不存在');
        }

        $deleted = DB::table('lottery_codes')
            ->where('prize_id', $prizeId)
            ->where('user_id', 0)
            ->delete();

        return $this->ok(['deleted' => $deleted, 'scope' => 'prize_unused']);
    }

    public function batchDeleteCodes(Request $request)
    {
        $data = $request->validate([
            'ids' => ['required', 'array', 'min:1', 'max:500'],
            'ids.*' => ['integer', 'min:1'],
        ]);

        $ids = array_values(array_unique(array_map('intval', $data['ids'])));

        $deleted = DB::table('lottery_codes')
            ->whereIn('id', $ids)
            ->where('user_id', 0)
            ->delete();

        return $this->ok([
            'deleted' => $deleted,
            'skipped' => count($ids) - $deleted,
        ]);
    }

    public function deleteCode(int $id)
    {
        $deleted = DB::table('lottery_codes')->where('id', $id)->delete();

        if (! $deleted) {
            return $this->fail('卡密不存在', 404);
        }

        return $this->ok(true);
    }

    public function draws(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('lottery_draws as d')
            ->leftJoin('users as u', 'u.id', '=', 'd.user_id')
            ->leftJoin('lottery_prizes as p', 'p.id', '=', 'd.prize_id');

        if ($prizeId = $request->query('prize_id')) {
            $query->where('d.prize_id', (int) $prizeId);
        }

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('d.code', 'like', "%{$keyword}%")
                    ->orWhere('u.username', 'like', "%{$keyword}%")
                    ->orWhere('u.nickname', 'like', "%{$keyword}%");

                if (ctype_digit($keyword)) {
                    $q->orWhere('d.user_id', (int) $keyword);
                }
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'd.id', 'd.user_id', 'd.prize_id', 'd.code', 'd.created_at',
                'u.username', 'u.nickname', 'p.name as prize_name', 'p.card_type',
            ])
            ->orderByDesc('d.id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function users(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('users')->select(['id', 'username', 'nickname', 'lottery_quota', 'created_at']);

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

        $items = $query->orderByDesc('id')->forPage($page, $pageSize)->get()
            ->map(fn ($user) => $this->formatLotteryUser($user));

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function setQuota(Request $request, int $id)
    {
        $data = $request->validate([
            'quota' => ['required', 'integer', 'min:-1', 'max:9999'],
        ]);

        if (! DB::table('users')->where('id', $id)->exists()) {
            return $this->fail('用户不存在', 404);
        }

        DB::table('users')->where('id', $id)->update(['lottery_quota' => $data['quota']]);

        return $this->ok($this->lotteryUserInfo($id));
    }

    public function resetQuota(Request $request, int $id)
    {
        if (! DB::table('users')->where('id', $id)->exists()) {
            return $this->fail('用户不存在', 404);
        }

        $now = now();
        $update = ['lottery_reset_at' => $now];

        if ($request->boolean('daily')) {
            $update['lottery_day_reset_at'] = $now;
        }

        DB::table('users')->where('id', $id)->update($update);

        return $this->ok($this->lotteryUserInfo($id));
    }

    public function setAllQuota(Request $request)
    {
        $data = $request->validate([
            'quota' => ['required', 'integer', 'min:-1', 'max:9999'],
        ]);

        $updated = DB::table('users')->update(['lottery_quota' => $data['quota']]);

        return $this->ok(['updated' => $updated]);
    }

    public function resetAllQuota(Request $request)
    {
        $now = now();
        $update = ['lottery_reset_at' => $now];

        if ($request->boolean('daily')) {
            $update['lottery_day_reset_at'] = $now;
        }

        return $this->ok(['updated' => DB::table('users')->update($update)]);
    }

    public function activityStats()
    {
        return $this->ok([
            'prizes' => DB::table('lottery_prizes')->count(),
            'codes_total' => DB::table('lottery_codes')->count(),
            'codes_unused' => DB::table('lottery_codes')->where('user_id', 0)->count(),
            'codes_used' => DB::table('lottery_codes')->where('user_id', '>', 0)->count(),
            'draws' => DB::table('lottery_draws')->count(),
            'users' => DB::table('users')->count(),
            'notices' => DB::table('notifications')->where('type', 'lottery')->count(),
        ]);
    }

    public function resetActivity()
    {
        $result = DB::transaction(function () {
            $draws = DB::table('lottery_draws')->delete();
            $released = DB::table('lottery_codes')
                ->where('user_id', '<>', 0)
                ->update(['user_id' => 0, 'used_at' => null]);
            $users = DB::table('users')->update([
                'lottery_reset_at' => now(),
                'lottery_day_reset_at' => now(),
            ]);
            $notices = DB::table('notifications')->where('type', 'lottery')->delete();

            return [
                'draws_deleted' => $draws,
                'codes_released' => $released,
                'users_reset' => $users,
                'notices_deleted' => $notices,
            ];
        });

        return $this->ok($result);
    }

    private function prizePayload(Request $request, int $id = 0): array
    {
        $rules = [
            'name' => ['required', 'string', 'max:50'],
            'card_type' => ['nullable', 'string', 'max:20'],
            'description' => ['nullable', 'string', 'max:255'],
            'weight' => ['nullable', 'integer', 'min:0', 'max:1000'],
            'sort_order' => ['nullable', 'integer', 'min:-99999', 'max:99999'],
            'is_active' => ['nullable', 'boolean'],
        ];

        $unique = Rule::unique('lottery_prizes', 'name');
        $rules['name'][] = $id > 0 ? $unique->ignore($id) : $unique;

        $data = $request->validate($rules);
        $type = trim((string) ($data['card_type'] ?? ''));

        return [
            'name' => trim($data['name']),
            'card_type' => $type !== '' ? $type : '通用',
            'description' => trim((string) ($data['description'] ?? '')),
            'sort_order' => (int) ($data['sort_order'] ?? 0),
            'is_active' => array_key_exists('is_active', $data) ? ($data['is_active'] ? 1 : 0) : 1,
            'weight' => array_key_exists('weight', $data) ? (int) $data['weight'] : 100,
        ];
    }

    private function prizeInfo(int $id): array
    {
        $prize = DB::table('lottery_prizes')->where('id', $id)->first();
        $count = DB::table('lottery_codes')
            ->where('prize_id', $id)
            ->selectRaw('count(*) as total, sum(user_id > 0) as used')
            ->first();
        $draws = DB::table('lottery_draws')->where('prize_id', $id)->count();

        return $this->formatPrize($prize, $count, $draws);
    }

    private function formatPrize(object $prize, ?object $count, int $draws): array
    {
        $total = (int) ($count->total ?? 0);
        $used = (int) ($count->used ?? 0);
        $weight = (int) $prize->weight;

        return [
            'id' => (int) $prize->id,
            'name' => (string) $prize->name,
            'card_type' => (string) $prize->card_type,
            'description' => (string) ($prize->description ?? ''),
            'sort_order' => (int) ($prize->sort_order ?? 0),
            'weight' => $weight > 0 ? $weight : 100,
            'is_active' => (bool) $prize->is_active,
            'code_total' => $total,
            'code_used' => $used,
            'left' => $total - $used,
            'draw_count' => $draws,
        ];
    }

    private function formatLotteryUser(object $user): array
    {
        $drawn = $this->drawnCount((int) $user->id);
        $quota = (int) $user->lottery_quota;
        $limit = $quota < 0 ? $this->defaultPerUserLimit() : $quota;

        return [
            'id' => (int) $user->id,
            'username' => (string) ($user->username ?? ''),
            'nickname' => (string) ($user->nickname ?? ''),
            'lottery_quota' => $quota,
            'drawn' => $drawn,
            'left' => max(0, $limit - $drawn),
            'created_at' => (string) ($user->created_at ?? ''),
        ];
    }

    private function lotteryUserInfo(int $id): array
    {
        $user = DB::table('users')->select(['id', 'username', 'nickname', 'lottery_quota', 'created_at'])
            ->where('id', $id)
            ->first();

        return $this->formatLotteryUser($user);
    }

    private function drawnCount(int $userId): int
    {
        return DB::table('lottery_draws as d')
            ->join('users as u', 'u.id', '=', 'd.user_id')
            ->where('d.user_id', $userId)
            ->where(function ($q) {
                $q->whereNull('u.lottery_reset_at')
                    ->orWhereColumn('d.created_at', '>', 'u.lottery_reset_at');
            })
            ->count();
    }

    private function defaultPerUserLimit(): int
    {
        $config = Setting::getJson('lottery_config');

        return max(0, (int) ($config['per_user_limit'] ?? 1));
    }

    private function formatConfig(array $data): array
    {
        return [
            'enabled' => (bool) ($data['enabled'] ?? false),
            'title' => (string) ($data['title'] ?? ''),
            'content' => (string) ($data['content'] ?? ''),
            'per_user_limit' => (int) ($data['per_user_limit'] ?? 0),
            'daily_limit' => (int) ($data['daily_limit'] ?? 0),
            'week_limit' => (int) ($data['week_limit'] ?? 0),
            'cooldown_seconds' => (int) ($data['cooldown_seconds'] ?? 0),
            'success_text' => (string) ($data['success_text'] ?? ''),
            'empty_text' => (string) ($data['empty_text'] ?? ''),
            'show_stock' => (bool) Settings::get('lottery.show_stock', false),
        ];
    }
}

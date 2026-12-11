<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use App\Models\Setting;
use Illuminate\Support\Facades\DB;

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
        ]);

        // 客户端只读这些字段，其余抽奖配置保留原值
        $merged = array_merge(Setting::getJson('lottery_config'), $data);
        Setting::putJson('lottery_config', $merged);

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

        return $this->ok($prizes->map(fn ($prize) => [
            'id' => $prize->id,
            'name' => $prize->name,
            'card_type' => $prize->card_type,
            'description' => $prize->description,
            'weight' => (int) $prize->weight,
            'is_active' => (bool) $prize->is_active,
            'code_total' => (int) ($counts[$prize->id]->total ?? 0),
            'code_used' => (int) ($counts[$prize->id]->used ?? 0),
        ]));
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
        ];
    }

    public function codes(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('lottery_codes as c')->leftJoin('lottery_prizes as p', 'p.id', '=', 'c.prize_id');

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
            ->select(['c.id', 'c.prize_id', 'c.code', 'c.user_id', 'c.used_at', 'c.created_at', 'p.name as prize_name'])
            ->orderByDesc('c.id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function importCodes(Request $request)
    {
        $data = $request->validate([
            'prize_id' => ['required', 'integer', 'exists:lottery_prizes,id'],
            'codes' => ['required', 'string'],
        ]);

        $lines = preg_split('/\r\n|\r|\n/', $data['codes']);
        $codes = collect($lines)->map(fn ($line) => trim($line))->filter()->unique()->values();

        if ($codes->isEmpty()) {
            return $this->fail('没有可导入的卡密');
        }

        $existing = [];
        foreach ($codes->chunk(500) as $chunk) {
            $existing = array_merge($existing, DB::table('lottery_codes')->whereIn('code', $chunk)->pluck('code')->all());
        }

        $new = $codes->reject(fn ($code) => in_array($code, $existing, true))->values();
        $inserted = 0;
        $now = now();

        foreach ($new->chunk(500) as $chunk) {
            $rows = $chunk->map(fn ($code) => [
                'prize_id' => $data['prize_id'],
                'code' => $code,
                'user_id' => 0,
                'created_at' => $now,
            ])->all();

            $inserted += DB::table('lottery_codes')->insertOrIgnore($rows);
        }

        return $this->ok([
            'inserted' => $inserted,
            'duplicated' => $codes->count() - $new->count(),
            'total' => $codes->count(),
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

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'd.id', 'd.user_id', 'd.prize_id', 'd.code', 'd.created_at',
                'u.username', 'u.nickname', 'p.name as prize_name',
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
}

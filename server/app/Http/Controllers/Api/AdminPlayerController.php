<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminPlayerController extends Controller
{
    use ApiResponse;

    public function apiConfig()
    {
        return $this->ok(['config' => $this->jsonSetting('player_api') ?: (object) []]);
    }

    public function saveApiConfig(Request $request)
    {
        $data = $request->validate([
            'url' => ['nullable', 'string', 'max:500'],
            'headers' => ['nullable', 'array'],
        ]);

        $url = trim((string) ($data['url'] ?? ''));

        if ($url !== '' && ! preg_match('#^https?://#i', $url)) {
            return $this->fail('URL 必须以 http(s):// 开头');
        }

        $config = ['url' => $url, 'headers' => $this->normalizeHeaders($data['headers'] ?? [])];
        $this->putSetting('player_api', json_encode($config, JSON_UNESCAPED_UNICODE));

        return $this->ok(['config' => $config]);
    }

    public function reportKey()
    {
        $key = (string) $this->getSetting('player_report_key');

        if ($key === '') {
            $key = bin2hex(random_bytes(16));
            $this->putSetting('player_report_key', $key);
        }

        return $this->ok(['key' => $key]);
    }

    public function saveReportKey(Request $request)
    {
        $data = $request->validate([
            'key' => ['required', 'string', 'min:16', 'max:128'],
        ]);

        $this->putSetting('player_report_key', trim($data['key']));

        return $this->ok(['key' => trim($data['key'])]);
    }

    public function cacheSet(Request $request)
    {
        $data = $request->validate([
            'qiu_id' => ['required', 'string', 'max:40'],
            'username' => ['nullable', 'string', 'max:80'],
            'avatar' => ['nullable', 'string', 'max:255'],
            'rank' => ['nullable', 'integer'],
            'rank_text' => ['nullable', 'string', 'max:60'],
            'level' => ['nullable', 'string', 'max:60'],
            'max_level' => ['nullable', 'string', 'max:60'],
            'record' => ['nullable', 'array'],
        ]);

        $qiuId = trim($data['qiu_id']);
        $row = [
            'qiu_id' => $qiuId,
            'username' => (string) ($data['username'] ?? ''),
            'avatar' => (string) ($data['avatar'] ?? ''),
            'rank_no' => (int) ($data['rank'] ?? 0),
            'rank_text' => (string) ($data['rank_text'] ?? ''),
            'level' => (string) ($data['level'] ?? ''),
            'max_level' => (string) ($data['max_level'] ?? ''),
            'record_json' => json_encode($data['record'] ?? [], JSON_UNESCAPED_UNICODE),
            'raw_json' => '{}',
            'updated_at' => now(),
        ];

        DB::table('player_cache')->upsert([$row], ['qiu_id'], [
            'username', 'avatar', 'rank_no', 'rank_text', 'level', 'max_level',
            'record_json', 'raw_json', 'updated_at',
        ]);

        return $this->ok($this->formatCache($qiuId));
    }

    public function cacheDelete(string $qiuId)
    {
        $deleted = DB::table('player_cache')->where('qiu_id', $qiuId)->delete();

        return $this->ok(['deleted' => $deleted]);
    }

    private function formatCache(string $qiuId): array
    {
        $row = DB::table('player_cache')->where('qiu_id', $qiuId)->first();

        if (! $row) {
            return [];
        }

        return [
            'qiu_id' => (string) $row->qiu_id,
            'username' => (string) $row->username,
            'avatar' => (string) $row->avatar,
            'rank' => (int) $row->rank_no,
            'rank_text' => (string) $row->rank_text,
            'level' => (string) $row->level,
            'max_level' => (string) $row->max_level,
            'record' => json_decode((string) $row->record_json, true) ?: [],
            'updated_at' => (string) $row->updated_at,
        ];
    }

    private function normalizeHeaders(array $headers): array
    {
        $out = [];

        foreach ($headers as $key => $value) {
            $key = trim((string) $key);
            if ($key === '' || ! is_scalar($value)) {
                continue;
            }
            $out[$key] = (string) $value;
            if (count($out) >= 20) {
                break;
            }
        }

        return $out;
    }

    private function jsonSetting(string $key): array
    {
        $data = json_decode((string) $this->getSetting($key), true);

        return is_array($data) ? $data : [];
    }

    private function getSetting(string $key): string
    {
        return (string) (DB::table('settings')->where('key', $key)->value('value') ?? '');
    }

    private function putSetting(string $key, string $value): void
    {
        DB::table('settings')->updateOrInsert(
            ['key' => $key],
            ['value' => $value, 'updated_at' => now()]
        );
    }
}

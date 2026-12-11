<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\Setting;
use Illuminate\Http\Request;

class AdminVersionController extends Controller
{
    use ApiResponse;

    private const KEY = 'latest_version';

    public function show()
    {
        return $this->ok($this->format(Setting::getJson(self::KEY)));
    }

    public function update(Request $request)
    {
        $data = $request->validate([
            'version' => ['required', 'string', 'max:50'],
            'url' => ['required', 'string', 'max:500'],
            'update_log' => ['nullable', 'string'],
            'update_mode' => ['nullable', 'string', 'max:30'],
            'force_update' => ['nullable', 'boolean'],
            'size_mb' => ['nullable', 'numeric', 'min:0'],
            'release_date' => ['nullable', 'date'],
        ]);

        // 保留 settings 里其他未知键，避免管理端只认识部分字段时丢配置
        $current = Setting::getJson(self::KEY);
        Setting::putJson(self::KEY, array_merge($current, $data));

        return $this->ok($this->format(array_merge($current, $data)));
    }

    private function format(array $data): array
    {
        return [
            'version' => (string) ($data['version'] ?? ''),
            'url' => (string) ($data['url'] ?? ''),
            'update_log' => (string) ($data['update_log'] ?? ''),
            'update_mode' => (string) ($data['update_mode'] ?? 'internal'),
            'force_update' => (bool) ($data['force_update'] ?? false),
            'size_mb' => (float) ($data['size_mb'] ?? 0),
            'release_date' => (string) ($data['release_date'] ?? ''),
        ];
    }
}

<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\Setting;
use App\Support\Settings;
use Illuminate\Http\Request;

class AdminNoticeController extends Controller
{
    use ApiResponse;

    private const KEY = 'notice';

    public function show()
    {
        return $this->ok(Settings::notice());
    }

    public function update(Request $request)
    {
        $data = $request->validate([
            'content' => ['nullable', 'string', 'max:'.max(1, (int) Settings::get('content.notice_max', 5000))],
            'mode' => ['nullable', 'in:every,daily,once'],
            'enabled' => ['nullable', 'boolean'],
        ]);

        // 沿用旧 JSON 键 notice（api.php 的 notice_get 也读它），只扩展字段。
        // 空字符串会被中间件转成 null，按请求里出现过的键写回，才能清空内容。
        $current = Settings::notice();
        $input = $request->all();
        $merged = [
            'content' => array_key_exists('content', $input)
                ? Settings::toPlainText((string) ($input['content'] ?? ''))
                : $current['content'],
            'mode' => $data['mode'] ?? $current['mode'],
            'enabled' => array_key_exists('enabled', $input) ? (bool) $input['enabled'] : $current['enabled'],
        ];

        Setting::putJson(self::KEY, $merged);

        return $this->ok(Settings::notice());
    }
}

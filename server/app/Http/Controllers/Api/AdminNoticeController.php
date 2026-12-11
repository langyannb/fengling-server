<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\Setting;
use Illuminate\Http\Request;

class AdminNoticeController extends Controller
{
    use ApiResponse;

    private const KEY = 'notice';

    public function show()
    {
        return $this->ok($this->format(Setting::getJson(self::KEY)));
    }

    public function update(Request $request)
    {
        // Flutter 客户端只在关于页把 content 当纯文本展示，mode/enabled 无引用。
        // 固定写回这两个字段，避免旧客户端读到空值。
        $data = $request->validate([
            'content' => ['required', 'string'],
        ]);

        $current = Setting::getJson(self::KEY);
        $merged = array_merge($current, [
            'content' => $data['content'],
            'mode' => 'every',
            'enabled' => 1,
        ]);

        Setting::putJson(self::KEY, $merged);

        return $this->ok($this->format($merged));
    }

    private function format(array $data): array
    {
        return [
            'content' => (string) ($data['content'] ?? ''),
            'mode' => (string) ($data['mode'] ?? 'every'),
            'enabled' => (bool) ($data['enabled'] ?? false),
        ];
    }
}

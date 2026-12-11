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
        $data = $request->validate([
            'content' => ['required', 'string'],
            'mode' => ['nullable', 'string', 'max:20'],
            'enabled' => ['nullable', 'boolean'],
        ]);

        $current = Setting::getJson(self::KEY);
        Setting::putJson(self::KEY, array_merge($current, $data));

        return $this->ok($this->format(array_merge($current, $data)));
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

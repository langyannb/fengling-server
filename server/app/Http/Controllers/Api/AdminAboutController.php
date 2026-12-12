<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\Setting;
use Illuminate\Http\Request;

class AdminAboutController extends Controller
{
    use ApiResponse;

    private const KEY = 'about_config';

    /** 客户端实际读取的字段 */
    private const EDITABLE = ['qq_group', 'qq_channel', 'donate', 'banner_text', 'banner_sub'];

    /** 返回给旧客户端的完整字段（历史字段保留，后台不再编辑） */
    private const FIELDS = [
        'app_name', 'intro', 'qq_group', 'qq_key', 'qq_url', 'qq_channel',
        'website', 'github', 'feedback', 'donate', 'banner_text', 'banner_sub',
    ];

    public function show()
    {
        return $this->ok($this->format(Setting::getJson(self::KEY)));
    }

    public function update(Request $request)
    {
        $rules = [];

        foreach (self::EDITABLE as $field) {
            $rules[$field] = ['nullable', 'string', 'max:500'];
        }

        $request->validate($rules);

        // 空字符串会被中间件转成 null，按“请求里出现过的键”写回，才能清空字段
        $input = $request->all();
        $data = [];

        foreach (self::EDITABLE as $field) {
            if (array_key_exists($field, $input)) {
                $data[$field] = (string) ($input[$field] ?? '');
            }
        }

        // 只写白名单字段，保留 settings 里未在表单出现的键
        $current = Setting::getJson(self::KEY);
        Setting::putJson(self::KEY, array_merge($current, $data));

        return $this->ok($this->format(array_merge($current, $data)));
    }

    private function format(array $data): array
    {
        $result = [];

        foreach (self::FIELDS as $field) {
            $result[$field] = (string) ($data[$field] ?? '');
        }

        return $result;
    }
}

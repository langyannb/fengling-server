<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\App;
use App\Services\UcDrive;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminUcController extends Controller
{
    use ApiResponse;

    private const RANK = ['apk' => 5, 'zip' => 4, 'rar' => 4, '7z' => 4, 'xapk' => 3, 'apks' => 3];

    public function status()
    {
        $status = UcDrive::status();

        return $this->ok([
            'logged_in' => (bool) ($status['logged_in'] ?? false),
            'nickname' => (string) ($status['nickname'] ?? ''),
            'account' => (string) ($status['account'] ?? ''),
            'login_time' => (int) ($status['login_time'] ?? 0),
            'login_time_text' => ! empty($status['login_time']) ? date('Y-m-d H:i:s', (int) $status['login_time']) : '',
            'cookie_len' => (int) ($status['cookie_len'] ?? 0),
        ]);
    }

    public function qr()
    {
        $result = UcDrive::qrCreate();

        if ((int) $result['code'] !== 0) {
            return $this->fail((string) $result['msg'], 1);
        }

        return $this->ok($result['data']);
    }

    public function qrPoll(Request $request)
    {
        $data = $request->validate(['token' => ['required', 'string', 'max:128']]);
        $result = UcDrive::qrPoll($data['token']);

        if ((int) $result['code'] !== 0) {
            return $this->fail((string) $result['msg'], 1);
        }

        return $this->ok($result['data']);
    }

    public function resolve(Request $request)
    {
        $data = $request->validate([
            'url' => ['required', 'string', 'max:500'],
            'pwd' => ['nullable', 'string', 'max:50'],
        ]);

        $result = UcDrive::resolve($data['url'], (string) ($data['pwd'] ?? ''));

        if ((int) $result['code'] !== 0) {
            return response()->json([
                'code' => (int) $result['code'] === 401 ? 401 : 1,
                'msg' => (string) $result['msg'],
                'data' => ['need_pwd' => ! empty($result['need_pwd'])],
            ]);
        }

        return $this->ok($this->withSuggest($result['data']));
    }

    public function import(Request $request)
    {
        $data = $request->validate([
            'url' => ['required', 'string', 'max:500'],
            'pwd' => ['nullable', 'string', 'max:50'],
            'name' => ['required', 'string', 'max:100'],
            'category_id' => ['nullable', 'integer', 'exists:categories,id'],
            'version' => ['nullable', 'string', 'max:50'],
            'package_name' => ['nullable', 'string', 'max:100'],
            'description' => ['nullable', 'string'],
            'icon' => ['nullable', 'string', 'max:255'],
            'screenshots' => ['nullable'],
        ]);

        $resolved = UcDrive::resolve($data['url'], (string) ($data['pwd'] ?? ''));

        if ((int) $resolved['code'] !== 0) {
            return $this->fail((string) $resolved['msg'], (int) $resolved['code'] === 401 ? 401 : 1);
        }

        $screenshots = $data['screenshots'] ?? '';
        if (is_array($screenshots)) {
            $screenshots = json_encode(array_values($screenshots), JSON_UNESCAPED_SLASHES);
        }

        $app = App::create([
            'category_id' => $data['category_id'] ?? null,
            'name' => $data['name'],
            'version' => $data['version'] ?? '',
            'package_name' => $data['package_name'] ?? '',
            'description' => $data['description'] ?? '',
            'icon' => $data['icon'] ?? '',
            'screenshots' => $screenshots,
            'download_count' => 0,
            'sort_order' => 0,
            'is_active' => true,
        ]);

        DB::table('pan_links')->insert([
            'app_id' => $app->id,
            'pan_type' => 'uc',
            'label' => 'UC 网盘',
            'url' => $data['url'],
            'password' => (string) ($data['pwd'] ?? ''),
            'sort_order' => 0,
            'is_active' => 1,
            'created_at' => now(),
        ]);

        return $this->ok(['app_id' => $app->id, 'files' => count($resolved['data']['files'])]);
    }

    public function logout()
    {
        UcDrive::clearAuth();

        return $this->ok(true);
    }

    /** 从文件清单里挑出主文件并给出软件名/版本建议 */
    private function withSuggest(array $data): array
    {
        $main = null;

        foreach ($data['files'] as $file) {
            if (! empty($file['isdir'])) {
                continue;
            }

            $weight = self::RANK[$file['ext']] ?? 1;

            if ($main === null || $weight > $main['_w'] || ($weight === $main['_w'] && $file['size'] > $main['size'])) {
                $file['_w'] = $weight;
                $main = $file;
            }
        }

        $guess = $main ? UcDrive::guessNameVersion($main['name']) : ['name' => '', 'version' => ''];

        $suggest = [
            'file' => $main['name'] ?? '',
            'name' => $guess['name'],
            'version' => $guess['version'],
            'size_mb' => $main['size_mb'] ?? 0,
            'kind' => $main['ext'] ?? '',
            'has_apk' => false,
            'images' => [],
            'packages' => [],
        ];

        foreach ($data['files'] as $file) {
            if (! empty($file['isdir'])) {
                continue;
            }

            if ($file['ext'] === 'apk') {
                $suggest['has_apk'] = true;
            }

            if (in_array($file['ext'], ['jpg', 'jpeg', 'png', 'webp'], true)) {
                $suggest['images'][] = $file['name'];
            }

            if (in_array($file['ext'], ['apk', 'zip', 'rar', '7z', 'xapk', 'apks'], true)) {
                $suggest['packages'][] = $file['name'];
            }
        }

        $data['suggest'] = $suggest;

        return $data;
    }
}

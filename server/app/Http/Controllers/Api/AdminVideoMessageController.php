<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use App\Models\Setting;
use Illuminate\Support\Facades\DB;

class AdminVideoMessageController extends Controller
{
    use ApiResponse;

    public function config()
    {
        $data = Setting::getJson('video_config');

        return $this->ok([
            'enabled' => (bool) ($data['enabled'] ?? false),
            'max_mb' => (int) ($data['max_mb'] ?? 0),
        ]);
    }

    public function updateConfig(Request $request)
    {
        $data = $request->validate([
            'enabled' => ['required', 'boolean'],
            'max_mb' => ['required', 'integer', 'min:1', 'max:2048'],
        ]);

        // 其余视频配置（总量/保留天数）后台不展示，保留原值
        $merged = array_merge(Setting::getJson('video_config'), $data);
        Setting::putJson('video_config', $merged);

        return $this->ok($data);
    }

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));
        $source = (string) $request->query('source', '');

        $groupQuery = DB::table('social_messages as m')
            ->leftJoin('users as u', 'u.id', '=', 'm.user_id')
            ->where('m.video', '<>', '')
            ->select([
                'm.id', DB::raw("'group' as source"), 'm.group_id as target_id', 'm.user_id',
                'm.video', 'm.video_duration', 'm.video_size', 'm.created_at',
                'u.username', 'u.nickname',
            ]);

        $pmQuery = DB::table('social_pm_messages as m')
            ->leftJoin('users as u', 'u.id', '=', 'm.from_user')
            ->where('m.video', '<>', '')
            ->select([
                'm.id', DB::raw("'pm' as source"), 'm.conv_id as target_id', 'm.from_user as user_id',
                'm.video', 'm.video_duration', 'm.video_size', 'm.created_at',
                'u.username', 'u.nickname',
            ]);

        if ($source === 'group') {
            $pmQuery->whereRaw('1 = 0');
        } elseif ($source === 'pm') {
            $groupQuery->whereRaw('1 = 0');
        }

        $union = $groupQuery->unionAll($pmQuery);
        $total = DB::query()->fromSub($union, 'v')->count();

        $items = DB::query()
            ->fromSub($union, 'v')
            ->orderByDesc('id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function destroy(Request $request, string $source, int $id)
    {
        if (! in_array($source, ['group', 'pm'], true)) {
            return $this->fail('来源不正确');
        }

        $table = $source === 'group' ? 'social_messages' : 'social_pm_messages';
        $deleted = DB::table($table)->where('id', $id)->delete();

        if (! $deleted) {
            return $this->fail('视频消息不存在', 404);
        }

        return $this->ok(true);
    }

    public function usage()
    {
        return $this->ok($this->usageStats());
    }

    public function clean(Request $request)
    {
        $data = $request->validate([
            'mode' => ['required', 'string', 'in:over_limit,all'],
        ]);

        $config = $this->videoConfig();
        $result = ['deleted' => 0, 'freed_bytes' => 0, 'visited' => 0, 'mode' => $data['mode']];

        $rows = [];
        foreach (['social_messages', 'social_pm_messages'] as $table) {
            DB::table($table)
                ->where('video', '<>', '')
                ->orderBy('created_at')
                ->orderBy('id')
                ->select(['id', 'video', 'video_size', 'created_at', 'content'])
                ->get()
                ->each(function ($row) use (&$rows, $table) {
                    $rows[] = [
                        'table' => $table,
                        'id' => (int) $row->id,
                        'video' => (string) $row->video,
                        'size' => (int) $row->video_size,
                        'created_at' => (string) $row->created_at,
                    ];
                });
        }

        $result['visited'] = count($rows);
        $total = array_sum(array_column($rows, 'size'));
        $limitBytes = $config['total_limit_mb'] * 1024 * 1024;
        $deadline = $config['keep_days'] > 0 ? now()->subDays($config['keep_days'])->timestamp : 0;
        $doomed = [];

        foreach ($rows as $index => $row) {
            $time = strtotime($row['created_at']) ?: 0;

            if ($data['mode'] === 'all' || ($deadline > 0 && $time > 0 && $time < $deadline)) {
                $doomed[$index] = true;
                $total -= $row['size'];
                continue;
            }

            if ($total > $limitBytes) {
                $doomed[$index] = true;
                $total -= $row['size'];
            }
        }

        foreach (array_keys($doomed) as $index) {
            $row = $rows[$index];
            $this->deleteObject($row['video']);
            DB::table($row['table'])->where('id', $row['id'])->update([
                'video' => '',
                'content' => DB::raw("IF(content LIKE '%[视频已清理]%', content, CONCAT(content, '[视频已清理]'))"),
            ]);
            $result['deleted']++;
            $result['freed_bytes'] += $row['size'];
        }

        $result['freed_mb'] = round($result['freed_bytes'] / 1048576, 2);
        $result['usage'] = $this->usageStats();

        return $this->ok($result);
    }

    private function usageStats(): array
    {
        $config = $this->videoConfig();
        $count = 0;
        $totalBytes = 0;
        $maxSize = 0;
        $oldestAt = '';
        $cleaned = 0;

        foreach (['social_messages', 'social_pm_messages'] as $table) {
            $count += DB::table($table)->where('video', '<>', '')->count();
            $totalBytes += (int) DB::table($table)->where('video', '<>', '')->sum('video_size');
            $maxSize = max($maxSize, (int) DB::table($table)->where('video', '<>', '')->max('video_size'));

            $oldest = DB::table($table)->where('video', '<>', '')->orderBy('created_at')->orderBy('id')->value('created_at');
            if ($oldest && ($oldestAt === '' || (string) $oldest < $oldestAt)) {
                $oldestAt = (string) $oldest;
            }

            $cleaned += DB::table($table)
                ->where(function ($q) {
                    $q->whereNull('video')->orWhere('video', '');
                })
                ->where('content', 'like', '%[视频已清理]%')
                ->count();
        }

        return [
            'count' => $count,
            'total_bytes' => $totalBytes,
            'total_mb' => round($totalBytes / 1048576, 2),
            'max_size' => $maxSize,
            'max_mb' => round($maxSize / 1048576, 2),
            'oldest_at' => $oldestAt,
            'cleaned_count' => $cleaned,
            'config' => $config,
            'server_upload_max_mb' => 0,
        ];
    }

    private function videoConfig(): array
    {
        $data = Setting::getJson('video_config');
        $config = array_merge([
            'enabled' => 1,
            'max_mb' => 100,
            'total_limit_mb' => 600,
            'keep_days' => 0,
            'auto_clean' => 1,
        ], $data);

        return [
            'enabled' => (int) $config['enabled'] ? 1 : 0,
            'max_mb' => max(1, min(500, (int) $config['max_mb'])),
            'total_limit_mb' => max(100, min(100000, (int) $config['total_limit_mb'])),
            'keep_days' => max(0, min(3650, (int) $config['keep_days'])),
            'auto_clean' => (int) $config['auto_clean'] ? 1 : 0,
        ];
    }

    /** 按旧站语义删 S3 对象；未配置 AWS_* 时静默跳过，只清数据库字段 */
    private function deleteObject(string $url): void
    {
        $disk = config('filesystems.disks.s3');
        $bucket = (string) ($disk['bucket'] ?? '');
        $endpoint = rtrim((string) ($disk['endpoint'] ?? ''), '/');
        $key = '';

        if ($bucket && $endpoint) {
            $base = rtrim((string) ($disk['url'] ?? ''), '/');

            if ($base !== '' && str_starts_with($url, $base.'/')) {
                $key = substr($url, strlen($base) + 1);
            } else {
                $path = ltrim((string) parse_url($url, PHP_URL_PATH), '/');
                $key = str_starts_with($path, $bucket.'/') ? substr($path, strlen($bucket) + 1) : $path;
            }
        }

        if ($bucket === '' || $endpoint === '' || $key === '') {
            return;
        }

        $access = (string) ($disk['key'] ?? '');
        $secret = (string) ($disk['secret'] ?? '');
        $region = (string) ($disk['region'] ?? '');

        if ($access === '' || $secret === '' || $region === '') {
            return;
        }

        $host = (string) parse_url($endpoint, PHP_URL_HOST);
        $path = '/'.$bucket.'/'.$key;
        $now = gmdate('Ymd\THis\Z');
        $date = gmdate('Ymd');
        $payload = hash('sha256', '');
        $headers = "host:{$host}\nx-amz-content-sha256:{$payload}\nx-amz-date:{$now}\n";
        $signed = 'host;x-amz-content-sha256;x-amz-date';
        $canonical = "DELETE\n{$path}\n\n{$headers}\n{$signed}\n{$payload}";
        $scope = "{$date}/{$region}/s3/aws4_request";
        $toSign = "AWS4-HMAC-SHA256\n{$now}\n{$scope}\n".hash('sha256', $canonical);
        $k = hash_hmac('sha256', $date, 'AWS4'.$secret, true);
        $k = hash_hmac('sha256', $region, $k, true);
        $k = hash_hmac('sha256', 's3', $k, true);
        $k = hash_hmac('sha256', 'aws4_request', $k, true);
        $signature = hash_hmac('sha256', $toSign, $k);

        $ch = curl_init($endpoint.$path);
        curl_setopt_array($ch, [
            CURLOPT_CUSTOMREQUEST => 'DELETE',
            CURLOPT_HTTPHEADER => [
                'Authorization: AWS4-HMAC-SHA256 Credential='.$access."/{$scope}, SignedHeaders={$signed}, Signature={$signature}",
                'x-amz-date: '.$now,
                'x-amz-content-sha256: '.$payload,
            ],
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_CONNECTTIMEOUT => 10,
            CURLOPT_TIMEOUT => 30,
        ]);
        curl_exec($ch);
        curl_close($ch);
    }
}

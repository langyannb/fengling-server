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
}

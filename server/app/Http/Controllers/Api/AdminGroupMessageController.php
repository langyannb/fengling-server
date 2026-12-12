<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminGroupMessageController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('social_messages as m')
            ->leftJoin('users as u', 'u.id', '=', 'm.user_id');

        if ($groupId = $request->query('group_id')) {
            $query->where('m.group_id', (int) $groupId);
        }

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where('m.content', 'like', "%{$keyword}%");
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'm.id', 'm.group_id', 'm.user_id', 'm.content', 'm.image', 'm.msg_type',
                'm.is_recalled', 'm.created_at', 'u.username', 'u.nickname',
            ])
            ->orderByDesc('m.id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
            'groups' => DB::table('social_groups')->orderBy('sort_order')->get(['id', 'name']),
        ]);
    }

    public function destroy(int $id)
    {
        $deleted = DB::table('social_messages')->where('id', $id)->delete();

        if (! $deleted) {
            return $this->fail('消息不存在', 404);
        }

        return $this->ok(true);
    }

    public function clear(Request $request)
    {
        $data = $request->validate([
            'group_id' => ['required', 'integer', 'exists:social_groups,id'],
            'keyword' => ['nullable', 'string', 'max:100'],
        ]);

        $query = DB::table('social_messages')->where('group_id', $data['group_id']);

        if ($keyword = trim((string) ($data['keyword'] ?? ''))) {
            $query->where('content', 'like', "%{$keyword}%");
        }

        $deleted = $query->count();

        if ($deleted > 0) {
            $query->delete();
        }

        return $this->ok(['deleted' => $deleted]);
    }
}

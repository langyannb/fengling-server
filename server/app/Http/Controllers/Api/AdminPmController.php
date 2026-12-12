<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminPmController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = DB::table('social_pms as p')
            ->leftJoin('users as ua', 'ua.id', '=', 'p.user_a')
            ->leftJoin('users as ub', 'ub.id', '=', 'p.user_b');

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('ua.username', 'like', "%{$keyword}%")
                    ->orWhere('ua.nickname', 'like', "%{$keyword}%")
                    ->orWhere('ub.username', 'like', "%{$keyword}%")
                    ->orWhere('ub.nickname', 'like', "%{$keyword}%");
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'p.id', 'p.user_a', 'p.user_b', 'p.last_message_id', 'p.last_at', 'p.created_at',
                'ua.username as a_username', 'ua.nickname as a_nickname',
                'ub.username as b_username', 'ub.nickname as b_nickname',
            ])
            ->orderByDesc('p.last_at')
            ->orderByDesc('p.id')
            ->forPage($page, $pageSize)
            ->get();

        $lastContents = DB::table('social_pm_messages')
            ->whereIn('id', $items->pluck('last_message_id')->filter())
            ->pluck('content', 'id');

        return $this->ok([
            'items' => $items->map(fn ($pm) => [
                'id' => $pm->id,
                'user_a' => ['id' => $pm->user_a, 'username' => $pm->a_username, 'nickname' => $pm->a_nickname],
                'user_b' => ['id' => $pm->user_b, 'username' => $pm->b_username, 'nickname' => $pm->b_nickname],
                'last_message' => (string) ($lastContents[$pm->last_message_id] ?? ''),
                'last_at' => $pm->last_at,
                'created_at' => (string) $pm->created_at,
            ]),
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function messages(Request $request, int $id)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(200, max(1, (int) $request->query('pageSize', 50)));

        $query = DB::table('social_pm_messages as m')
            ->leftJoin('users as u', 'u.id', '=', 'm.from_user')
            ->where('m.conv_id', $id);

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'm.id', 'm.conv_id', 'm.from_user', 'm.to_user', 'm.content', 'm.image',
                'm.msg_type', 'm.is_recalled', 'm.created_at', 'u.username', 'u.nickname',
            ])
            ->orderBy('m.id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function destroy(int $id)
    {
        if (! DB::table('social_pms')->where('id', $id)->exists()) {
            return $this->fail('会话不存在', 404);
        }

        $deleted = DB::transaction(function () use ($id) {
            $count = DB::table('social_pm_messages')->where('conv_id', $id)->count();
            DB::table('social_pm_messages')->where('conv_id', $id)->delete();
            DB::table('social_pms')->where('id', $id)->update([
                'last_message_id' => 0,
                'last_at' => null,
            ]);

            return $count;
        });

        return $this->ok(['deleted' => $deleted]);
    }

    public function destroyMessage(int $id, int $messageId)
    {
        $message = DB::table('social_pm_messages')
            ->where('id', $messageId)
            ->where('conv_id', $id)
            ->first();

        if (! $message) {
            return $this->fail('消息不存在', 404);
        }

        DB::transaction(function () use ($id, $messageId) {
            DB::table('social_pm_messages')->where('id', $messageId)->delete();

            $lastId = (int) DB::table('social_pm_messages')->where('conv_id', $id)->max('id');
            $lastAt = $lastId > 0
                ? DB::table('social_pm_messages')->where('id', $lastId)->value('created_at')
                : null;

            DB::table('social_pms')->where('id', $id)->update([
                'last_message_id' => $lastId,
                'last_at' => $lastAt,
            ]);
        });

        return $this->ok(['deleted' => 1]);
    }
}

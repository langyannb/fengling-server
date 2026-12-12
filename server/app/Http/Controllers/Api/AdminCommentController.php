<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminCommentController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = DB::table('app_comments as c')
            ->leftJoin('apps as a', 'a.id', '=', 'c.app_id')
            ->leftJoin('users as u', 'u.id', '=', 'c.user_id')
            ->where('c.is_deleted', 0);

        if ($appId = $request->query('app_id')) {
            $query->where('c.app_id', (int) $appId);
        }

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('c.content', 'like', "%{$keyword}%")
                    ->orWhere('a.name', 'like', "%{$keyword}%")
                    ->orWhere('u.username', 'like', "%{$keyword}%")
                    ->orWhere('u.nickname', 'like', "%{$keyword}%");
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'c.id', 'c.app_id', 'c.user_id', 'c.rating', 'c.content', 'c.created_at',
                'a.name as app_name', 'u.username', 'u.nickname',
            ])
            ->orderByDesc('c.id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn ($row) => [
                'id' => $row->id,
                'app_id' => $row->app_id,
                'app_name' => $row->app_name,
                'user_id' => $row->user_id,
                'username' => $row->username,
                'nickname' => $row->nickname,
                'rating' => $row->rating === null ? null : (int) $row->rating,
                'content' => (string) $row->content,
                'created_at' => (string) $row->created_at,
            ]);

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function destroy(int $id)
    {
        $comment = DB::table('app_comments')->where('id', $id)->where('is_deleted', 0)->first();

        if (! $comment) {
            return $this->fail('评论不存在', 404);
        }

        // 客户端按 is_deleted 过滤，软删保留审计
        DB::table('app_comments')->where('id', $id)->update(['is_deleted' => 1]);

        return $this->ok(true);
    }
}

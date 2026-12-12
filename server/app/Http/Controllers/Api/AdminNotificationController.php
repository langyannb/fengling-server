<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminNotificationController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = DB::table('notifications as n')->leftJoin('users as u', 'u.id', '=', 'n.user_id');

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('n.title', 'like', "%{$keyword}%")->orWhere('n.content', 'like', "%{$keyword}%");
            });
        }

        if ($type = $request->query('type')) {
            $query->where('n.type', (string) $type);
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'n.id', 'n.user_id', 'n.title', 'n.content', 'n.type', 'n.link',
                'n.is_read', 'n.created_at', 'u.username', 'u.nickname',
            ])
            ->orderByDesc('n.id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function store(Request $request)
    {
        $data = $request->validate([
            'title' => ['required', 'string', 'max:100'],
            'content' => ['required', 'string'],
            'type' => ['nullable', 'string', 'max:20'],
            'link' => ['nullable', 'string', 'max:500'],
            'target' => ['required', 'string', 'in:user,all'],
            'user_id' => ['nullable', 'integer', 'exists:users,id'],
        ]);

        $type = $data['type'] ?? 'system';
        $targets = $data['target'] === 'all'
            ? DB::table('users')->orderBy('id')->pluck('id')
            : collect([(int) $data['user_id']]);

        if ($data['target'] === 'user' && ! $data['user_id']) {
            return $this->fail('请选择目标用户');
        }

        $now = now();
        $inserted = 0;

        foreach ($targets->chunk(500) as $chunk) {
            $rows = $chunk->map(fn ($userId) => [
                'user_id' => $userId,
                'title' => $data['title'],
                'content' => $data['content'],
                'type' => $type,
                'link' => (string) ($data['link'] ?? ''),
                'is_read' => 0,
                'created_at' => $now,
            ])->all();

            DB::table('notifications')->insert($rows);
            $inserted += count($rows);
        }

        return $this->ok(['inserted' => $inserted]);
    }

    public function destroy(int $id)
    {
        $deleted = DB::table('notifications')->where('id', $id)->delete();

        if (! $deleted) {
            return $this->fail('通知不存在', 404);
        }

        return $this->ok(true);
    }
}

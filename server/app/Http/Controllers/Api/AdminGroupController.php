<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use App\Support\Settings;
use Illuminate\Support\Facades\DB;

class AdminGroupController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = DB::table('social_groups');

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where('name', 'like', "%{$keyword}%");
        }

        $total = (clone $query)->count();

        $items = $query
            ->orderBy('sort_order')
            ->orderBy('id')
            ->forPage($page, $pageSize)
            ->get();

        $memberCounts = DB::table('social_group_members')
            ->whereIn('group_id', $items->pluck('id'))
            ->selectRaw('group_id, count(*) as total')
            ->groupBy('group_id')
            ->pluck('total', 'group_id');

        return $this->ok([
            'items' => $items->map(fn ($group) => $this->format($group, (int) ($memberCounts[$group->id] ?? 0))),
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function update(Request $request, int $id)
    {
        $group = DB::table('social_groups')->where('id', $id)->first();

        if (! $group) {
            return $this->fail('群组不存在', 404);
        }

        $data = $request->validate([
            'name' => ['required', 'string', 'max:'.max(1, (int) Settings::get('content.group_name_max', 20)), 'unique:social_groups,name,'.$id],
            'icon' => ['nullable', 'string', 'max:255'],
            'description' => ['nullable', 'string', 'max:'.max(1, (int) Settings::get('content.group_desc_max', 100))],
            'notice' => ['nullable', 'string', 'max:'.max(1, (int) Settings::get('content.group_notice_max', 500))],
            'sort_order' => ['nullable', 'integer'],
            'is_active' => ['required', 'boolean'],
            'all_muted' => ['required', 'boolean'],
        ]);

        DB::table('social_groups')->where('id', $id)->update($data);

        return $this->ok($this->format(DB::table('social_groups')->where('id', $id)->first()));
    }

    public function destroy(int $id)
    {
        $group = DB::table('social_groups')->where('id', $id)->first();

        if (! $group) {
            return $this->fail('群组不存在', 404);
        }

        // 解散群：移除群与成员关系，聊天记录保留以便追溯
        DB::transaction(function () use ($id) {
            DB::table('social_group_members')->where('group_id', $id)->delete();
            DB::table('social_groups')->where('id', $id)->delete();
        });

        return $this->ok(true);
    }

    public function members(Request $request, int $id)
    {
        if (! DB::table('social_groups')->where('id', $id)->exists()) {
            return $this->fail('群组不存在', 404);
        }

        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(60, max(1, (int) $request->query('pageSize', 30)));

        $query = DB::table('social_group_members as m')
            ->join('users as u', 'u.id', '=', 'm.user_id')
            ->where('m.group_id', $id);

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('u.username', 'like', "%{$keyword}%")
                    ->orWhere('u.nickname', 'like', "%{$keyword}%");
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'u.id', 'u.username', 'u.nickname', 'u.avatar', 'u.tags', 'u.role as global_role',
                'm.role as group_role', 'm.joined_at',
            ])
            ->orderByRaw("FIELD(m.role, 'owner', 'admin', 'member')")
            ->orderBy('m.joined_at')
            ->orderBy('m.id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn ($row) => [
                'id' => (int) $row->id,
                'username' => (string) ($row->username ?? ''),
                'nickname' => (string) (($row->nickname ?? '') !== '' ? $row->nickname : ($row->username ?? '')),
                'avatar' => (string) ($row->avatar ?? ''),
                'tags' => $this->tagsArray((string) ($row->tags ?? '')),
                'global_role' => (string) ($row->global_role ?? 'user'),
                'group_role' => (string) $row->group_role,
                'joined_at' => (string) ($row->joined_at ?? ''),
            ]);

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function removeMember(int $id, int $userId)
    {
        if (! DB::table('social_groups')->where('id', $id)->exists()) {
            return $this->fail('群组不存在', 404);
        }

        $deleted = DB::table('social_group_members')
            ->where('group_id', $id)
            ->where('user_id', $userId)
            ->delete();

        if (! $deleted) {
            return $this->fail('成员不存在', 404);
        }

        return $this->ok([
            'group_id' => $id,
            'user_id' => $userId,
            'removed' => 1,
            'member_count' => DB::table('social_group_members')->where('group_id', $id)->count(),
        ]);
    }

    private function tagsArray(string $raw): array
    {
        $out = [];

        foreach (explode(',', $raw) as $tag) {
            $tag = trim($tag);
            if ($tag === '' || mb_strlen($tag) > 10 || in_array($tag, $out, true)) {
                continue;
            }
            $out[] = $tag;
            if (count($out) >= 5) {
                break;
            }
        }

        return $out;
    }

    private function format(object $group, ?int $memberCount = null): array
    {
        return [
            'id' => $group->id,
            'name' => $group->name,
            'icon' => $group->icon,
            'description' => $group->description,
            'notice' => $group->notice,
            'sort_order' => (int) $group->sort_order,
            'is_active' => (bool) $group->is_active,
            'all_muted' => (bool) $group->all_muted,
            'created_at' => (string) $group->created_at,
            'member_count' => $memberCount,
        ];
    }
}

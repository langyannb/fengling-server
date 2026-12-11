<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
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
            'name' => ['required', 'string', 'max:50', 'unique:social_groups,name,'.$id],
            'icon' => ['nullable', 'string', 'max:255'],
            'description' => ['nullable', 'string', 'max:255'],
            'notice' => ['nullable', 'string'],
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

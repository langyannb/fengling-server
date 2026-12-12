<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\User;
use App\Support\Settings;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminUserController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = User::query()->select([
            'id', 'username', 'nickname', 'email', 'avatar', 'bio',
            'role', 'is_active', 'created_at', 'last_login_at',
        ]);

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('username', 'like', "%{$keyword}%")
                    ->orWhere('nickname', 'like', "%{$keyword}%")
                    ->orWhere('email', 'like', "%{$keyword}%");
            });
        }

        if ($role = $request->query('role')) {
            $query->where('role', (string) $role);
        }

        $isActive = $request->query('is_active');
        if ($isActive !== null && $isActive !== '') {
            $query->where('is_active', (bool) $isActive);
        }

        $total = (clone $query)->count();

        $items = $query
            ->orderByDesc('id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn (User $user) => $this->format($user));

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function update(Request $request, int $id)
    {
        $user = User::find($id);

        if (! $user) {
            return $this->fail('用户不存在', 404);
        }

        // 只允许这三个字段，密码与 token 不接受外部修改
        $data = $request->validate([
            'nickname' => ['nullable', 'string', 'max:'.max(1, (int) Settings::get('content.nickname_max', 20))],
            'bio' => ['nullable', 'string', 'max:'.max(1, (int) Settings::get('content.bio_max', 100))],
            'tags' => ['nullable', 'string', 'max:255'],
            'role' => ['required', 'string', 'in:user,admin'],
            'is_active' => ['required', 'boolean'],
        ]);

        // 空字符串会经中间件转为 null，写回列默认 '' 避免 NOT NULL 报错
        $data['bio'] = (string) ($data['bio'] ?? '');
        $data['tags'] = (string) ($data['tags'] ?? '');

        if ($user->role === 'admin' && $data['role'] !== 'admin' && User::where('role', 'admin')->count() <= 1) {
            return $this->fail('不能取消最后一个管理员的权限');
        }

        $user->fill($data)->save();

        return $this->ok($this->format($user));
    }

    public function destroy(Request $request, int $id)
    {
        $current = $request->attributes->get('admin_user');

        if ($current && $current->id === $id) {
            return $this->fail('不能删除当前登录账号');
        }

        $user = User::find($id);

        if (! $user) {
            return $this->fail('用户不存在', 404);
        }

        if ($user->role === 'admin' && User::where('role', 'admin')->count() <= 1) {
            return $this->fail('不能删除最后一个管理员');
        }

        $result = DB::transaction(function () use ($id) {
            $counts = $this->deleteCounts($id);

            // 清私聊与群聊消息；评论软删保留审计
            DB::table('social_pm_messages')->where('from_user', $id)->orWhere('to_user', $id)->delete();
            DB::table('social_pms')->where('user_a', $id)->orWhere('user_b', $id)->delete();
            DB::table('social_messages')->where('user_id', $id)->delete();
            DB::table('app_comments')->where('user_id', $id)->update(['is_deleted' => 1]);
            DB::table('social_group_members')->where('user_id', $id)->delete();
            DB::table('social_user_mutes')->where('user_id', $id)->delete();
            DB::table('notifications')->where('user_id', $id)->delete();
            DB::table('sessions')->where('user_id', $id)->delete();

            // 抽奖记录一并清掉，已发卡密退回卡密池
            $codeIds = DB::table('lottery_draws')->where('user_id', $id)->pluck('code_id')->filter()->all();
            if ($codeIds) {
                DB::table('lottery_codes')->whereIn('id', $codeIds)->update(['user_id' => 0, 'used_at' => null]);
            }
            DB::table('lottery_draws')->where('user_id', $id)->delete();

            DB::table('users')->where('id', $id)->delete();

            return $counts;
        });

        return $this->ok($result);
    }

    public function destroyPreview(int $id)
    {
        if (! DB::table('users')->where('id', $id)->exists()) {
            return $this->fail('用户不存在', 404);
        }

        return $this->ok($this->deleteCounts($id));
    }

    public function mute(Request $request, int $id)
    {
        $data = $request->validate([
            'group_id' => ['nullable', 'integer', 'exists:social_groups,id'],
            'until_at' => ['nullable', 'date'],
            'minutes' => ['nullable', 'integer', 'min:0', 'max:432000'],
            'reason' => ['nullable', 'string', 'max:60'],
        ]);

        $user = DB::table('users')->where('id', $id)->first();

        if (! $user) {
            return $this->fail('用户不存在', 404);
        }

        if (($user->role ?? '') === 'admin') {
            return $this->fail('不能禁言管理员');
        }

        $groupId = (int) ($data['group_id'] ?? 0);
        $untilAt = $data['until_at'] ?? null;

        if (! $untilAt) {
            $minutes = (int) ($data['minutes'] ?? 0);
            $untilAt = $minutes > 0 ? now()->addMinutes($minutes) : null;
        }

        $reason = trim((string) ($data['reason'] ?? ''));
        $adminId = (int) ($request->attributes->get('admin_user')->id ?? 0);

        DB::table('social_user_mutes')->updateOrInsert(
            ['group_id' => $groupId, 'user_id' => $id],
            [
                'until_at' => $untilAt,
                'reason' => $reason,
                'created_by' => $adminId,
                'created_at' => now(),
            ]
        );

        return $this->ok([
            'user_id' => $id,
            'group_id' => $groupId,
            'until_at' => $untilAt ? (string) $untilAt : '',
            'reason' => $reason,
        ]);
    }

    public function unmute(Request $request, int $id)
    {
        $groupId = (int) $request->input('group_id', 0);

        $removed = DB::table('social_user_mutes')
            ->where('user_id', $id)
            ->where('group_id', $groupId)
            ->delete();

        return $this->ok(['user_id' => $id, 'group_id' => $groupId, 'removed' => $removed]);
    }

    public function setTags(Request $request, int $id)
    {
        if (! DB::table('users')->where('id', $id)->exists()) {
            return $this->fail('用户不存在', 404);
        }

        $tags = $this->normalizeTags((string) $request->input('tags', ''));
        DB::table('users')->where('id', $id)->update(['tags' => implode(',', $tags)]);

        return $this->ok(['user_id' => $id, 'tags' => $tags]);
    }

    private function deleteCounts(int $id): array
    {
        return [
            'social_messages' => DB::table('social_messages')->where('user_id', $id)->count(),
            'pm_messages' => DB::table('social_pm_messages')
                ->where('from_user', $id)
                ->orWhere('to_user', $id)
                ->count(),
            'pm_conversations' => DB::table('social_pms')
                ->where('user_a', $id)
                ->orWhere('user_b', $id)
                ->count(),
            'comments' => DB::table('app_comments')->where('user_id', $id)->where('is_deleted', 0)->count(),
            'group_memberships' => DB::table('social_group_members')->where('user_id', $id)->count(),
            'notifications' => DB::table('notifications')->where('user_id', $id)->count(),
            'lottery_draws' => DB::table('lottery_draws')->where('user_id', $id)->count(),
        ];
    }

    private function normalizeTags(string $raw): array
    {
        $out = [];

        foreach (preg_split('/[,，、]+/u', $raw) ?: [] as $tag) {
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

    private function format(User $user): array
    {
        return [
            'id' => $user->id,
            'username' => $user->username,
            'nickname' => $user->nickname,
            'email' => $user->email,
            'avatar' => $user->avatar,
            'bio' => $user->bio,
            'tags' => $user->tags,
            'role' => $user->role,
            'is_active' => (bool) $user->is_active,
            'created_at' => (string) $user->created_at,
            'last_login_at' => (string) $user->last_login_at,
        ];
    }
}

<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\User;
use Illuminate\Http\Request;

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
            'nickname' => ['nullable', 'string', 'max:50'],
            'bio' => ['nullable', 'string', 'max:255'],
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

        $user->delete();

        return $this->ok(true);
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

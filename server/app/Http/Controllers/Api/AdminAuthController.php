<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Str;

class AdminAuthController extends Controller
{
    public function login(Request $request)
    {
        $data = $request->validate([
            'username' => ['required', 'string'],
            'password' => ['required', 'string'],
        ]);

        $user = User::where('username', $data['username'])
            ->orWhere('email', $data['username'])
            ->first();

        if (! $user || ! Hash::check($data['password'], $user->password)) {
            return response()->json(['code' => 1001, 'msg' => '用户名或密码错误', 'data' => null]);
        }

        if ($user->role !== 'admin' || ! $user->is_active) {
            return response()->json(['code' => 1002, 'msg' => '该账号没有后台权限', 'data' => null]);
        }

        // 复用已有 token：后台单账号多端/多标签页不互相踢下线
        $user->token = $user->token ?: Str::random(64);
        $user->last_login_at = now();
        $user->save();

        return response()->json([
            'code' => 0,
            'msg' => 'ok',
            'data' => [
                'token' => $user->token,
                'refreshToken' => '',
                'user' => $this->userInfo($user),
            ],
        ]);
    }

    public function me(Request $request)
    {
        return response()->json([
            'code' => 0,
            'msg' => 'ok',
            'data' => $this->userInfo($request->attributes->get('admin_user')),
        ]);
    }

    private function userInfo(User $user): array
    {
        return [
            'userId' => (string) $user->id,
            'userName' => (string) ($user->nickname ?: $user->username),
            'roles' => [$user->role],
            'buttons' => [],
        ];
    }
}

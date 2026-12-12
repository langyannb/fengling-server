<?php

namespace App\Http\Middleware;

use App\Models\User;
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Bearer token 校验，token 存在 users.token 列。
 * shortcut: 单 token 不支持多设备/过期，后台原型够用；上线换 Sanctum。
 */
class AdminToken
{
    public function handle(Request $request, Closure $next): Response
    {
        $token = $request->bearerToken();
        $user = $token
            ? User::where('token', $token)->where('role', 'admin')->where('is_active', true)->first()
            : null;

        if (! $user) {
            return response()->json(['code' => 401, 'msg' => '未登录或登录已过期', 'data' => null]);
        }

        $request->attributes->set('admin_user', $user);

        return $next($request);
    }
}

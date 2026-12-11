<?php

namespace App\Http\Middleware;

use App\Models\User;
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/** 客户端 Bearer token（与旧站共用 users.token） */
class UserToken
{
    public function handle(Request $request, Closure $next): Response
    {
        $token = $request->bearerToken();
        $user = $token
            ? User::where('token', $token)->where('is_active', true)->first()
            : null;

        if (! $user) {
            return response()->json(['code' => 401, 'msg' => '未登录或登录已过期', 'data' => null]);
        }

        $request->attributes->set('user', $user);

        return $next($request);
    }
}

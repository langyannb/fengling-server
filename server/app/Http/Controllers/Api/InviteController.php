<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\User;
use App\Support\InviteCodes;
use App\Support\Settings;
use Carbon\Carbon;
use Illuminate\Database\QueryException;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class InviteController extends Controller
{
    use ApiResponse;

    public function show(Request $request)
    {
        $user = $request->attributes->get('user');
        $code = InviteCodes::ensure($user);

        return $this->ok([
            'invite_code' => $code,
            'invited_count' => DB::table('invites')->where('inviter_id', $user->id)->count(),
            'total_points' => (int) DB::table('invites')->where('inviter_id', $user->id)->sum('inviter_points'),
            'recent' => DB::table('invites as i')
                ->join('users as u', 'u.id', '=', 'i.invitee_id')
                ->where('i.inviter_id', $user->id)
                ->orderByDesc('i.id')
                ->limit(20)
                ->get(['u.username', 'u.nickname', 'i.invitee_points', 'i.created_at'])
                ->map(fn ($row) => [
                    'username' => (string) $row->username,
                    'nickname' => (string) ($row->nickname ?: $row->username),
                    'points' => (int) $row->invitee_points,
                    'created_at' => (string) $row->created_at,
                ]),
        ]);
    }

    public function bind(Request $request)
    {
        $data = $request->validate([
            'code' => ['required', 'string', 'min:6', 'max:12'],
        ]);

        /** @var User $user */
        $user = $request->attributes->get('user');
        $code = strtoupper(trim($data['code']));

        if (DB::table('invites')->where('invitee_id', $user->id)->exists()) {
            return $this->fail('你已经绑定过邀请码了');
        }

        if ($user->created_at && Carbon::parse($user->created_at)->lt(now()->subDays(max(1, (int) Settings::get('points.invite_bind_days', 7))))) {
            return $this->fail('注册超过 '.max(1, (int) Settings::get('points.invite_bind_days', 7)).' 天，不能再补填邀请码');
        }

        $inviter = User::where('invite_code', $code)->where('is_active', true)->first();

        if (! $inviter) {
            return $this->fail('邀请码不存在');
        }

        if ((int) $inviter->id === (int) $user->id) {
            return $this->fail('不能绑定自己的邀请码');
        }

        $ip = (string) $request->ip();
        $ipLimit = (int) Settings::get('points.invite_ip_limit', 5);

        if ($ipLimit > 0 && DB::table('invites')->where('ip', $ip)->where('created_at', '>=', now()->subDay())->count() >= $ipLimit) {
            return $this->fail('今天绑定太频繁，请稍后再试');
        }

        $dailyCap = (int) Settings::get('points.invite_daily_cap', 20);

        if ($dailyCap > 0 && DB::table('invites')
            ->where('inviter_id', $inviter->id)
            ->where('created_at', '>=', now()->startOfDay())
            ->count() >= $dailyCap) {
            return $this->fail('该邀请码今天已达邀请上限');
        }

        $inviterPoints = max(0, (int) Settings::get('points.invite_inviter', 50));
        $inviteePoints = max(0, (int) Settings::get('points.invite_invitee', 30));

        try {
            $result = DB::transaction(function () use ($user, $inviter, $code, $ip, $inviterPoints, $inviteePoints) {
                $invitee = DB::table('users')->where('id', $user->id)->lockForUpdate()->first();
                $owner = DB::table('users')->where('id', $inviter->id)->lockForUpdate()->first();

                $inviteId = DB::table('invites')->insertGetId([
                    'inviter_id' => $owner->id,
                    'invitee_id' => $invitee->id,
                    'code' => $code,
                    'inviter_points' => $inviterPoints,
                    'invitee_points' => $inviteePoints,
                    'ip' => $ip,
                    'created_at' => now(),
                ]);

                $ownerBalance = (int) $owner->points + $inviterPoints;
                $inviteeBalance = (int) $invitee->points + $inviteePoints;

                DB::table('users')->where('id', $owner->id)->update(['points' => $ownerBalance]);
                DB::table('users')->where('id', $invitee->id)->update(['points' => $inviteeBalance]);

                DB::table('points_log')->insert([
                    [
                        'user_id' => $owner->id,
                        'amount' => $inviterPoints,
                        'balance_after' => $ownerBalance,
                        'type' => 'invite',
                        'ref_id' => $inviteId,
                        'note' => '邀请好友 '.($invitee->nickname ?: $invitee->username),
                        'created_at' => now(),
                    ],
                    [
                        'user_id' => $invitee->id,
                        'amount' => $inviteePoints,
                        'balance_after' => $inviteeBalance,
                        'type' => 'invite',
                        'ref_id' => $inviteId,
                        'note' => '接受邀请 '.($owner->nickname ?: $owner->username),
                        'created_at' => now(),
                    ],
                ]);

                return [
                    'inviter_points' => $inviterPoints,
                    'invitee_points' => $inviteePoints,
                    'inviter_balance' => $ownerBalance,
                    'invitee_balance' => $inviteeBalance,
                ];
            });
        } catch (QueryException $e) {
            return $this->fail('你已经绑定过邀请码了');
        }

        return $this->ok($result);
    }
}

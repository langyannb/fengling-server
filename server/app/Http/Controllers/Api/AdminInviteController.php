<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminInviteController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = DB::table('invites as i')
            ->join('users as inviter', 'inviter.id', '=', 'i.inviter_id')
            ->join('users as invitee', 'invitee.id', '=', 'i.invitee_id');

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('inviter.username', 'like', "%{$keyword}%")
                    ->orWhere('inviter.nickname', 'like', "%{$keyword}%")
                    ->orWhere('invitee.username', 'like', "%{$keyword}%")
                    ->orWhere('invitee.nickname', 'like', "%{$keyword}%");
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->select([
                'i.id', 'i.code', 'i.inviter_id', 'i.invitee_id',
                'i.inviter_points', 'i.invitee_points', 'i.created_at',
                'inviter.username as inviter_username', 'inviter.nickname as inviter_nickname',
                'invitee.username as invitee_username', 'invitee.nickname as invitee_nickname',
            ])
            ->orderByDesc('i.id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn ($row) => [
                'id' => (int) $row->id,
                'code' => (string) $row->code,
                'inviter_id' => (int) $row->inviter_id,
                'invitee_id' => (int) $row->invitee_id,
                'inviter_name' => (string) ($row->inviter_nickname ?: $row->inviter_username),
                'inviter_username' => (string) $row->inviter_username,
                'invitee_name' => (string) ($row->invitee_nickname ?: $row->invitee_username),
                'invitee_username' => (string) $row->invitee_username,
                'inviter_points' => (int) $row->inviter_points,
                'invitee_points' => (int) $row->invitee_points,
                'created_at' => (string) $row->created_at,
            ]);

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }
}

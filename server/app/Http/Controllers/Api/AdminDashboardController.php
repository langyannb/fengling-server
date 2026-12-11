<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Support\Facades\DB;

class AdminDashboardController extends Controller
{
    use ApiResponse;

    public function index()
    {
        $today = now()->toDateString();
        $days = collect(range(6, 0))->map(fn ($offset) => now()->subDays($offset)->toDateString());

        $usersByDay = DB::table('users')
            ->where('created_at', '>=', $days->first().' 00:00:00')
            ->selectRaw('DATE(created_at) as day, count(*) as total')
            ->groupBy('day')
            ->pluck('total', 'day');

        $appsByDay = DB::table('apps')
            ->where('created_at', '>=', $days->first().' 00:00:00')
            ->selectRaw('DATE(created_at) as day, count(*) as total')
            ->groupBy('day')
            ->pluck('total', 'day');

        return $this->ok([
            'apps' => [
                'total' => DB::table('apps')->count(),
                'today' => DB::table('apps')->whereDate('created_at', $today)->count(),
            ],
            'users' => [
                'total' => DB::table('users')->count(),
                'today' => DB::table('users')->whereDate('created_at', $today)->count(),
            ],
            'downloads' => (int) DB::table('apps')->sum('download_count'),
            'comments' => DB::table('app_comments')->where('is_deleted', 0)->count(),
            'groups' => DB::table('social_groups')->count(),
            'crash_reports' => DB::table('crash_reports')->count(),
            'harm_reports' => DB::table('harm_reports')->where('status', 0)->count(),
            'series' => $days->map(fn ($day) => [
                'date' => $day,
                'users' => (int) ($usersByDay[$day] ?? 0),
                'apps' => (int) ($appsByDay[$day] ?? 0),
            ])->values(),
        ]);
    }
}

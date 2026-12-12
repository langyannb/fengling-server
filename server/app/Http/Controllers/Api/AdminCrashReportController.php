<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminCrashReportController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = DB::table('crash_reports');

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('device', 'like', "%{$keyword}%")
                    ->orWhere('app_version', 'like', "%{$keyword}%")
                    ->orWhere('android_version', 'like', "%{$keyword}%");
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->select(['id', 'device', 'android_version', 'app_version', 'ip', 'created_at'])
            ->orderByDesc('id')
            ->forPage($page, $pageSize)
            ->get();

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function show(int $id)
    {
        $report = DB::table('crash_reports')->where('id', $id)->first();

        if (! $report) {
            return $this->fail('崩溃报告不存在', 404);
        }

        return $this->ok($report);
    }
}

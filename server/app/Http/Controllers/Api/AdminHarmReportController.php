<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminHarmReportController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = DB::table('harm_reports');

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('app_name', 'like', "%{$keyword}%")->orWhere('content', 'like', "%{$keyword}%");
            });
        }

        $status = $request->query('status');
        if ($status !== null && $status !== '') {
            $query->where('status', (int) $status);
        }

        $total = (clone $query)->count();

        $items = $query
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

    public function update(Request $request, int $id)
    {
        $report = DB::table('harm_reports')->where('id', $id)->first();

        if (! $report) {
            return $this->fail('反馈不存在', 404);
        }

        $data = $request->validate([
            'status' => ['required', 'integer', 'in:0,1,2'],
        ]);

        DB::table('harm_reports')->where('id', $id)->update(['status' => $data['status']]);

        return $this->ok(DB::table('harm_reports')->where('id', $id)->first());
    }
}

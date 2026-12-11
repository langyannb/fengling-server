<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Models\App;
use App\Models\Category;
use Illuminate\Http\Request;

class AdminAppController extends Controller
{
    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = App::query()->with('category:id,name,color');

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('name', 'like', "%{$keyword}%")
                    ->orWhere('package_name', 'like', "%{$keyword}%");
            });
        }

        if ($categoryId = $request->query('category_id')) {
            $query->where('category_id', (int) $categoryId);
        }

        $isActive = $request->query('is_active');
        if ($isActive !== null && $isActive !== '') {
            $query->where('is_active', (bool) $isActive);
        }

        $total = (clone $query)->count();

        $items = $query
            ->orderByDesc('sort_order')
            ->orderByDesc('download_count')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn (App $app) => [
                'id' => $app->id,
                'name' => $app->name,
                'icon' => $app->icon,
                'category_id' => $app->category_id,
                'category_name' => $app->category?->name,
                'package_name' => $app->package_name,
                'version' => $app->version,
                'download_count' => $app->download_count,
                'is_active' => $app->is_active,
                'updated_at' => (string) $app->updated_at,
            ]);

        return response()->json([
            'code' => 0,
            'msg' => 'ok',
            'data' => [
                'items' => $items,
                'total' => $total,
                'page' => $page,
                'pageSize' => $pageSize,
                'categories' => Category::orderBy('sort_order')->get(['id', 'name', 'color']),
            ],
        ]);
    }
}

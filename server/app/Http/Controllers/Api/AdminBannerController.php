<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\Banner;
use Illuminate\Http\Request;

class AdminBannerController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = Banner::query();

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where('title', 'like', "%{$keyword}%");
        }

        $isActive = $request->query('is_active');
        if ($isActive !== null && $isActive !== '') {
            $query->where('is_active', (bool) $isActive);
        }

        $total = (clone $query)->count();

        $items = $query
            ->orderBy('sort_order')
            ->orderByDesc('id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn (Banner $banner) => $this->format($banner));

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function store(Request $request)
    {
        $banner = Banner::create($this->validateData($request));

        return $this->ok($this->format($banner));
    }

    public function update(Request $request, int $id)
    {
        $banner = Banner::find($id);

        if (! $banner) {
            return $this->fail('轮播图不存在', 404);
        }

        $banner->fill($this->validateData($request))->save();

        return $this->ok($this->format($banner));
    }

    public function destroy(int $id)
    {
        $banner = Banner::find($id);

        if (! $banner) {
            return $this->fail('轮播图不存在', 404);
        }

        $banner->delete();

        return $this->ok(true);
    }

    private function validateData(Request $request): array
    {
        return $request->validate([
            'image' => ['required', 'string', 'max:500'],
            'title' => ['nullable', 'string', 'max:100'],
            'app_id' => ['nullable', 'integer'],
            'url' => ['nullable', 'string', 'max:500'],
            'sort_order' => ['nullable', 'integer'],
            'is_active' => ['nullable', 'boolean'],
        ]);
    }

    private function format(Banner $banner): array
    {
        return [
            'id' => $banner->id,
            'image' => $banner->image,
            'title' => $banner->title,
            'app_id' => $banner->app_id,
            'url' => $banner->url,
            'sort_order' => $banner->sort_order,
            'is_active' => (bool) $banner->is_active,
        ];
    }
}

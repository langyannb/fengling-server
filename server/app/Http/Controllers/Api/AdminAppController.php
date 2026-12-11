<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Models\App;
use App\Models\Category;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;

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
            ->map(fn (App $app) => $this->format($app));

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

    public function categories()
    {
        return response()->json([
            'code' => 0,
            'msg' => 'ok',
            'data' => Category::orderBy('sort_order')->get(['id', 'name', 'color']),
        ]);
    }

    public function show(int $id)
    {
        $app = App::with('category:id,name,color')->find($id);

        if (! $app) {
            return response()->json(['code' => 404, 'msg' => '软件不存在', 'data' => null]);
        }

        return response()->json(['code' => 0, 'msg' => 'ok', 'data' => $this->format($app)]);
    }

    public function update(Request $request, int $id)
    {
        $app = App::find($id);

        if (! $app) {
            return response()->json(['code' => 404, 'msg' => '软件不存在', 'data' => null]);
        }

        $data = $request->validate([
            'name' => ['required', 'string', 'max:100'],
            'category_id' => ['nullable', 'integer', 'exists:categories,id'],
            'package_name' => ['nullable', 'string', 'max:100'],
            'version' => ['nullable', 'string', 'max:50'],
            'download_count' => ['nullable', 'integer', 'min:0'],
            'rating' => ['nullable', 'numeric', 'between:0,5'],
            'is_active' => ['nullable', 'boolean'],
            'sort_order' => ['nullable', 'integer'],
            'description' => ['nullable', 'string'],
            'icon' => ['nullable', 'string', 'max:255'],
            'screenshots' => ['nullable'],
            'is_new' => ['nullable', 'boolean'],
            'is_featured' => ['nullable', 'boolean'],
            'is_top' => ['nullable', 'boolean'],
            'release_date' => ['nullable', 'date'],
            'contributor_qq' => ['nullable', 'string', 'max:20'],
        ]);

        if (isset($data['screenshots']) && is_array($data['screenshots'])) {
            $data['screenshots'] = json_encode(array_values($data['screenshots']), JSON_UNESCAPED_SLASHES);
        }

        // 新品由 new_until 决定（公开接口同款逻辑）：勾选 = 现在 + 7 天，取消 = null
        if (array_key_exists('is_new', $data)) {
            $isNew = (bool) $data['is_new'];
            $data['is_new'] = $isNew ? 1 : 0;
            $data['new_until'] = $isNew ? now()->addDays(7) : null;
        }

        $app->fill($data)->save();

        return response()->json([
            'code' => 0,
            'msg' => 'ok',
            'data' => $this->format($app->load('category:id,name,color')),
        ]);
    }

    public function upload(Request $request)
    {
        $file = $request->file('file');

        if (! $file || ! $file->isValid()) {
            return response()->json(['code' => 1, 'msg' => '上传文件无效', 'data' => null]);
        }

        $ext = strtolower($file->getClientOriginalExtension());
        $allowed = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'apk', 'zip'];

        if (! in_array($ext, $allowed, true)) {
            return response()->json(['code' => 1, 'msg' => '只支持图片或 apk/zip 文件', 'data' => null]);
        }

        if ($file->getSize() > 150 * 1024 * 1024) {
            return response()->json(['code' => 1, 'msg' => '文件不能超过 150MB', 'data' => null]);
        }

        $path = $file->store('uploads', 'public');

        return response()->json([
            'code' => 0,
            'msg' => 'ok',
            'data' => ['url' => '/storage/'.$path],
        ]);
    }

    private function format(App $app): array
    {
        return [
            'id' => $app->id,
            'name' => $app->name,
            'icon' => $app->icon,
            'category_id' => $app->category_id,
            'category_name' => $app->category?->name,
            'package_name' => $app->package_name,
            'version' => $app->version,
            'download_count' => $app->download_count,
            'rating' => (float) $app->rating,
            'sort_order' => $app->sort_order,
            'description' => $app->description,
            'screenshots' => $app->screenshots,
            'is_active' => $app->is_active,
            'is_new' => $app->new_until && strtotime((string) $app->new_until) > time(),
            'new_until' => $app->new_until ? (string) $app->new_until : '',
            'is_featured' => (bool) $app->is_featured,
            'is_top' => (bool) $app->is_top,
            'release_date' => $app->release_date ? (string) $app->release_date : '',
            'contributor_qq' => (string) $app->contributor_qq,
            'updated_at' => (string) $app->updated_at,
        ];
    }
}

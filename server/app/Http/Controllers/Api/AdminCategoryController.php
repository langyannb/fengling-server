<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\App;
use App\Models\Category;
use Illuminate\Http\Request;

class AdminCategoryController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 20)));

        $query = Category::query();

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where('name', 'like', "%{$keyword}%");
        }

        $isActive = $request->query('is_active');
        if ($isActive !== null && $isActive !== '') {
            $query->where('is_active', (bool) $isActive);
        }

        $parentId = $request->query('parent_id');
        if ($parentId !== null && $parentId !== '') {
            $query->where('parent_id', (int) $parentId);
        }

        $total = (clone $query)->count();

        $parents = Category::where('parent_id', 0)
            ->orderBy('sort_order')
            ->orderBy('id')
            ->get(['id', 'name'])
            ->keyBy('id');

        $items = $query
            ->orderBy('parent_id')
            ->orderBy('sort_order')
            ->orderBy('id')
            ->forPage($page, $pageSize)
            ->get()
            ->map(fn (Category $category) => $this->format($category, $parents->get($category->parent_id)?->name));

        return $this->ok([
            'items' => $items,
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
            'parents' => $parents->values(),
        ]);
    }

    /** 分类下拉（一级 + 两级扁平） */
    public function options()
    {
        return $this->ok(
            Category::orderBy('parent_id')
                ->orderBy('sort_order')
                ->get(['id', 'name', 'parent_id'])
        );
    }

    public function store(Request $request)
    {
        $data = $this->validateData($request);

        if ($error = $this->checkParent(null, $data['parent_id'] ?? 0)) {
            return $error;
        }

        $category = Category::create($data);

        return $this->ok($this->format($category));
    }

    public function update(Request $request, int $id)
    {
        $category = Category::find($id);

        if (! $category) {
            return $this->fail('分类不存在', 404);
        }

        $data = $this->validateData($request, $category);

        if ($error = $this->checkParent($category, $data['parent_id'] ?? 0)) {
            return $error;
        }

        $category->fill($data)->save();

        return $this->ok($this->format($category));
    }

    public function destroy(int $id)
    {
        $category = Category::find($id);

        if (! $category) {
            return $this->fail('分类不存在', 404);
        }

        if (Category::where('parent_id', $id)->exists()) {
            return $this->fail('该分类下还有子分类，请先删除子分类');
        }

        if (App::where('category_id', $id)->exists()) {
            return $this->fail('该分类下还有软件，不能删除');
        }

        $category->delete();

        return $this->ok(true);
    }

    private function validateData(Request $request, ?Category $category = null): array
    {
        return $request->validate([
            'name' => ['required', 'string', 'max:50', 'unique:categories,name'.($category ? ','.$category->id : '')],
            'parent_id' => ['nullable', 'integer', 'min:0'],
            'color' => ['nullable', 'string', 'max:20'],
            'icon' => ['nullable', 'string', 'max:255'],
            'sort_order' => ['nullable', 'integer'],
            'is_active' => ['nullable', 'boolean'],
        ]);
    }

    private function checkParent(?Category $category, int $parentId)
    {
        if (! $parentId) {
            return null;
        }

        if ($category && $parentId === $category->id) {
            return $this->fail('父级不能是自己');
        }

        $parent = Category::find($parentId);

        if (! $parent) {
            return $this->fail('父级分类不存在');
        }

        if ($parent->parent_id !== 0) {
            return $this->fail('只支持两级分类，父级必须是一级分类');
        }

        if ($category && Category::where('parent_id', $category->id)->where('id', $parent->id)->exists()) {
            return $this->fail('不能把子分类设为父级');
        }

        return null;
    }

    private function format(Category $category, ?string $parentName = null): array
    {
        return [
            'id' => $category->id,
            'parent_id' => $category->parent_id,
            'parent_name' => $parentName,
            'name' => $category->name,
            'color' => $category->color,
            'icon' => $category->icon,
            'sort_order' => $category->sort_order,
            'is_active' => (bool) $category->is_active,
        ];
    }
}

<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Models\App;
use App\Models\Contributor;
use Illuminate\Http\Request;

class AdminContributorController extends Controller
{
    use ApiResponse;

    public function index(Request $request)
    {
        $page = max(1, (int) $request->query('page', 1));
        $pageSize = min(100, max(1, (int) $request->query('pageSize', 10)));

        $query = Contributor::query();

        if ($keyword = trim((string) $request->query('keyword', ''))) {
            $query->where(function ($q) use ($keyword) {
                $q->where('name', 'like', "%{$keyword}%")->orWhere('qq', 'like', "%{$keyword}%");
            });
        }

        $total = (clone $query)->count();

        $items = $query
            ->orderBy('sort_order')
            ->orderBy('id')
            ->forPage($page, $pageSize)
            ->get();

        $counts = App::whereIn('contributor_qq', $items->pluck('qq'))
            ->selectRaw('contributor_qq, count(*) as total')
            ->groupBy('contributor_qq')
            ->pluck('total', 'contributor_qq');

        return $this->ok([
            'items' => $items->map(fn (Contributor $item) => $this->format($item, (int) ($counts[$item->qq] ?? 0))),
            'total' => $total,
            'page' => $page,
            'pageSize' => $pageSize,
        ]);
    }

    public function store(Request $request)
    {
        $contributor = Contributor::create($this->validateData($request));

        return $this->ok($this->format($contributor, 0));
    }

    public function update(Request $request, int $id)
    {
        $contributor = Contributor::find($id);

        if (! $contributor) {
            return $this->fail('投稿人不存在', 404);
        }

        $contributor->fill($this->validateData($request, $contributor))->save();

        return $this->ok($this->format($contributor, 0));
    }

    public function destroy(int $id)
    {
        $contributor = Contributor::find($id);

        if (! $contributor) {
            return $this->fail('投稿人不存在', 404);
        }

        $contributor->delete();

        return $this->ok(true);
    }

    private function validateData(Request $request, ?Contributor $contributor = null): array
    {
        return $request->validate([
            'qq' => ['required', 'string', 'max:20', 'unique:contributors,qq'.($contributor ? ','.$contributor->id : '')],
            'name' => ['nullable', 'string', 'max:50'],
            'bio' => ['nullable', 'string', 'max:255'],
            'sort_order' => ['nullable', 'integer'],
        ]);
    }

    private function format(Contributor $contributor, int $appCount): array
    {
        return [
            'id' => $contributor->id,
            'qq' => $contributor->qq,
            'name' => $contributor->name,
            'bio' => $contributor->bio,
            'sort_order' => $contributor->sort_order,
            'avatar' => $contributor->qq ? 'https://q1.qlogo.cn/g?b=qq&nk='.$contributor->qq.'&s=100' : '',
            'app_count' => $appCount,
        ];
    }
}

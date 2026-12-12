<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminProductController extends Controller
{
    use ApiResponse;

    public function index()
    {
        $items = DB::table('point_products')->orderBy('sort_order')->orderBy('id')->get()
            ->map(fn ($row) => $this->format($row));

        return $this->ok($items);
    }

    public function store(Request $request)
    {
        $data = $this->payload($request);
        $data['created_at'] = now();
        $id = DB::table('point_products')->insertGetId($data);

        return $this->ok($this->format(DB::table('point_products')->where('id', $id)->first()));
    }

    public function update(Request $request, int $id)
    {
        if (! DB::table('point_products')->where('id', $id)->exists()) {
            return $this->fail('商品不存在', 404);
        }

        DB::table('point_products')->where('id', $id)->update($this->payload($request));

        return $this->ok($this->format(DB::table('point_products')->where('id', $id)->first()));
    }

    public function destroy(int $id)
    {
        if (DB::table('orders')->where('product_id', $id)->exists()) {
            return $this->fail('该商品已有订单，不能删除，请改为下架');
        }

        $deleted = DB::table('point_products')->where('id', $id)->delete();

        if (! $deleted) {
            return $this->fail('商品不存在', 404);
        }

        return $this->ok(true);
    }

    private function payload(Request $request): array
    {
        $data = $request->validate([
            'name' => ['required', 'string', 'max:80'],
            'kind' => ['required', 'in:exchange_quota,points_pack'],
            'points' => ['required', 'integer', 'min:0', 'max:10000000'],
            'quota' => ['nullable', 'integer', 'min:0', 'max:1000000'],
            'price_cents' => ['required', 'integer', 'min:0', 'max:100000000'],
            'enabled' => ['required', 'boolean'],
            'sort_order' => ['nullable', 'integer', 'min:-99999', 'max:99999'],
            'description' => ['nullable', 'string', 'max:255'],
        ]);

        if ($data['kind'] === 'exchange_quota' && (int) ($data['quota'] ?? 0) <= 0) {
            throw \Illuminate\Validation\ValidationException::withMessages(['quota' => '兑换商品必须配置兑换次数']);
        }

        if ($data['kind'] === 'points_pack' && ((int) $data['points'] <= 0 || (int) $data['price_cents'] <= 0)) {
            throw \Illuminate\Validation\ValidationException::withMessages(['points' => '积分包必须配置积分和价格']);
        }

        return [
            'name' => trim($data['name']),
            'kind' => $data['kind'],
            'points' => (int) $data['points'],
            'quota' => (int) ($data['quota'] ?? 0),
            'price_cents' => (int) $data['price_cents'],
            'enabled' => $data['enabled'] ? 1 : 0,
            'sort_order' => (int) ($data['sort_order'] ?? 0),
            'description' => trim((string) ($data['description'] ?? '')),
        ];
    }

    private function format(object $row): array
    {
        return [
            'id' => (int) $row->id,
            'name' => (string) $row->name,
            'kind' => (string) $row->kind,
            'points' => (int) $row->points,
            'quota' => (int) $row->quota,
            'price_cents' => (int) $row->price_cents,
            'price' => number_format($row->price_cents / 100, 2, '.', ''),
            'enabled' => (bool) $row->enabled,
            'sort_order' => (int) $row->sort_order,
            'description' => (string) $row->description,
            'created_at' => (string) ($row->created_at ?? ''),
        ];
    }
}

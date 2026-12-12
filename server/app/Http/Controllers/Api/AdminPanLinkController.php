<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminPanLinkController extends Controller
{
    use ApiResponse;

    public function index(int $appId)
    {
        if (! DB::table('apps')->where('id', $appId)->exists()) {
            return $this->fail('软件不存在', 404);
        }

        return $this->ok(
            DB::table('pan_links')
                ->where('app_id', $appId)
                ->orderBy('sort_order')
                ->orderBy('id')
                ->get()
        );
    }

    public function store(Request $request, int $appId)
    {
        if (! DB::table('apps')->where('id', $appId)->exists()) {
            return $this->fail('软件不存在', 404);
        }

        $data = $this->validateData($request);
        $data['app_id'] = $appId;
        $data['created_at'] = now();

        $id = DB::table('pan_links')->insertGetId($data);

        return $this->ok(DB::table('pan_links')->where('id', $id)->first());
    }

    public function update(Request $request, int $appId, int $linkId)
    {
        $link = DB::table('pan_links')->where('id', $linkId)->where('app_id', $appId)->first();

        if (! $link) {
            return $this->fail('链接不存在', 404);
        }

        DB::table('pan_links')->where('id', $linkId)->update($this->validateData($request));

        return $this->ok(DB::table('pan_links')->where('id', $linkId)->first());
    }

    public function destroy(int $appId, int $linkId)
    {
        $deleted = DB::table('pan_links')->where('id', $linkId)->where('app_id', $appId)->delete();

        if (! $deleted) {
            return $this->fail('链接不存在', 404);
        }

        return $this->ok(true);
    }

    private function validateData(Request $request): array
    {
        return $request->validate([
            'pan_type' => ['required', 'string', 'max:20'],
            'label' => ['nullable', 'string', 'max:50'],
            'url' => ['required', 'string', 'max:2000'],
            'password' => ['nullable', 'string', 'max:50'],
            'sort_order' => ['nullable', 'integer'],
            'is_active' => ['nullable', 'boolean'],
        ]);
    }
}

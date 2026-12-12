<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AdminTagController extends Controller
{
    use ApiResponse;

    private const KEY = 'user_tag_presets';

    public function index()
    {
        return $this->ok([
            'presets' => $this->presets(),
            'used' => $this->usedTags(),
        ]);
    }

    public function store(Request $request)
    {
        $data = $request->validate([
            'tag' => ['required', 'string', 'max:10'],
        ]);

        $tag = trim($data['tag']);
        $presets = $this->presets();

        if (! in_array($tag, $presets, true)) {
            if (count($presets) >= 30) {
                return $this->fail('预设标签最多 30 个');
            }
            $presets[] = $tag;
        }

        $this->save($presets);

        return $this->ok(['presets' => $presets]);
    }

    public function destroy(string $tag)
    {
        $tag = trim(urldecode($tag));
        $presets = array_values(array_filter($this->presets(), fn ($item) => (string) $item !== $tag));

        $this->save($presets);

        return $this->ok(['presets' => $presets]);
    }

    private function presets(): array
    {
        $raw = DB::table('settings')->where('key', self::KEY)->value('value');
        $data = json_decode((string) $raw, true);

        return is_array($data) ? array_values(array_filter($data, 'is_string')) : [];
    }

    private function usedTags(): array
    {
        $used = [];

        foreach (DB::table('users')->where('tags', '<>', '')->pluck('tags') as $raw) {
            foreach (explode(',', (string) $raw) as $tag) {
                $tag = trim($tag);
                if ($tag !== '' && mb_strlen($tag) <= 10 && ! in_array($tag, $used, true)) {
                    $used[] = $tag;
                }
            }
        }

        return $used;
    }

    private function save(array $presets): void
    {
        DB::table('settings')->updateOrInsert(
            ['key' => self::KEY],
            ['value' => json_encode(array_values($presets), JSON_UNESCAPED_UNICODE), 'updated_at' => now()]
        );
    }
}

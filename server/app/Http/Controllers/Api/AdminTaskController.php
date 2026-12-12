<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\Rule;

class AdminTaskController extends Controller
{
    use ApiResponse;

    private const CONDITIONS = ['checkin', 'invite', 'comment', 'manual'];

    public function index()
    {
        $tasks = DB::table('tasks')->orderBy('sort_order')->orderBy('id')->get();

        return $this->ok($tasks->map(fn ($task) => $this->format($task)));
    }

    public function store(Request $request)
    {
        $data = $this->payload($request);
        $data['created_at'] = now();
        $id = DB::table('tasks')->insertGetId($data);

        return $this->ok($this->format(DB::table('tasks')->where('id', $id)->first()));
    }

    public function update(Request $request, int $id)
    {
        $task = DB::table('tasks')->where('id', $id)->first();

        if (! $task) {
            return $this->fail('任务不存在', 404);
        }

        $data = $this->payload($request, $id);
        unset($data['key']); // 内置任务 key 不允许改，避免断掉历史领取记录
        DB::table('tasks')->where('id', $id)->update($data);

        return $this->ok($this->format(DB::table('tasks')->where('id', $id)->first()));
    }

    public function destroy(int $id)
    {
        $deleted = DB::table('tasks')->where('id', $id)->delete();

        if (! $deleted) {
            return $this->fail('任务不存在', 404);
        }

        return $this->ok(true);
    }

    private function payload(Request $request, int $id = 0): array
    {
        $rules = [
            'name' => ['required', 'string', 'max:60'],
            'description' => ['nullable', 'string', 'max:255'],
            'points' => ['required', 'integer', 'min:0', 'max:1000000'],
            'daily_limit' => ['required', 'integer', 'min:0', 'max:999'],
            'condition_type' => ['required', Rule::in(self::CONDITIONS)],
            'condition_value' => ['nullable', 'integer', 'min:0', 'max:1000000'],
            'enabled' => ['required', 'boolean'],
            'sort_order' => ['nullable', 'integer', 'min:-99999', 'max:99999'],
        ];

        if ($id === 0) {
            $rules['key'] = ['required', 'string', 'max:40', 'regex:/^[a-z0-9_]{2,40}$/', 'unique:tasks,key'];
        }

        $data = $request->validate($rules);

        return [
            'key' => $data['key'] ?? null,
            'name' => trim($data['name']),
            'description' => trim((string) ($data['description'] ?? '')),
            'points' => (int) $data['points'],
            'daily_limit' => (int) $data['daily_limit'],
            'condition_type' => $data['condition_type'],
            'condition_value' => (int) ($data['condition_value'] ?? 0),
            'enabled' => $data['enabled'] ? 1 : 0,
            'sort_order' => (int) ($data['sort_order'] ?? 0),
        ];
    }

    private function format(object $task): array
    {
        return [
            'id' => (int) $task->id,
            'key' => (string) $task->key,
            'name' => (string) $task->name,
            'description' => (string) $task->description,
            'points' => (int) $task->points,
            'daily_limit' => (int) $task->daily_limit,
            'condition_type' => (string) $task->condition_type,
            'condition_value' => (int) $task->condition_value,
            'enabled' => (bool) $task->enabled,
            'sort_order' => (int) $task->sort_order,
            'created_at' => (string) ($task->created_at ?? ''),
        ];
    }
}

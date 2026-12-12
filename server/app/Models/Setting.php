<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Setting extends Model
{
    protected $table = 'settings';

    public $timestamps = false;

    protected $fillable = ['key', 'value'];

    /** 读取 JSON 类型的配置项，损坏或缺失时返回空数组 */
    public static function getJson(string $key): array
    {
        $row = static::where('key', $key)->first();

        if (! $row || ! is_string($row->value)) {
            return [];
        }

        $data = json_decode($row->value, true);

        return is_array($data) ? $data : [];
    }

    public static function putJson(string $key, array $data): void
    {
        static::updateOrCreate(
            ['key' => $key],
            ['value' => json_encode($data, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES)],
        );
    }
}

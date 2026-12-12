<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Banner extends Model
{
    protected $table = 'banners';

    public $timestamps = false;

    protected $fillable = ['image', 'title', 'app_id', 'url', 'sort_order', 'is_active'];

    protected function casts(): array
    {
        return [
            'app_id' => 'integer',
            'sort_order' => 'integer',
            'is_active' => 'boolean',
        ];
    }
}

<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class App extends Model
{
    protected $fillable = [
        'category_id',
        'name',
        'icon',
        'version',
        'release_date',
        'is_new',
        'new_until',
        'description',
        'screenshots',
        'contributor_qq',
        'package_name',
        'download_count',
        'rating',
        'sort_order',
        'pack_id',
        'is_top',
        'is_featured',
        'is_active',
    ];

    protected function casts(): array
    {
        return [
            'release_date' => 'date',
            'download_count' => 'integer',
            'rating' => 'decimal:1',
            'sort_order' => 'integer',
            'is_new' => 'boolean',
            'is_top' => 'boolean',
            'is_featured' => 'boolean',
            'is_active' => 'boolean',
        ];
    }

    public function category(): BelongsTo
    {
        return $this->belongsTo(Category::class);
    }
}

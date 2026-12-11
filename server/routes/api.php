<?php

use App\Http\Controllers\Api\AdminAppController;
use App\Http\Controllers\Api\AdminAuthController;
use App\Http\Controllers\Api\AdminBannerController;
use App\Http\Controllers\Api\AdminCategoryController;
use App\Http\Controllers\Api\AdminVersionController;
use Illuminate\Support\Facades\Route;

Route::prefix('admin')->group(function () {
    Route::post('login', [AdminAuthController::class, 'login']);

    Route::middleware('admin.token')->group(function () {
        Route::get('me', [AdminAuthController::class, 'me']);

        Route::get('apps', [AdminAppController::class, 'index']);
        Route::get('apps/{id}', [AdminAppController::class, 'show'])->whereNumber('id');
        Route::put('apps/{id}', [AdminAppController::class, 'update'])->whereNumber('id');
        Route::get('category-options', [AdminAppController::class, 'categories']);
        Route::post('upload', [AdminAppController::class, 'upload']);

        Route::get('categories', [AdminCategoryController::class, 'index']);
        Route::post('categories', [AdminCategoryController::class, 'store']);
        Route::put('categories/{id}', [AdminCategoryController::class, 'update'])->whereNumber('id');
        Route::delete('categories/{id}', [AdminCategoryController::class, 'destroy'])->whereNumber('id');

        Route::get('banners', [AdminBannerController::class, 'index']);
        Route::post('banners', [AdminBannerController::class, 'store']);
        Route::put('banners/{id}', [AdminBannerController::class, 'update'])->whereNumber('id');
        Route::delete('banners/{id}', [AdminBannerController::class, 'destroy'])->whereNumber('id');

        Route::get('version', [AdminVersionController::class, 'show']);
        Route::put('version', [AdminVersionController::class, 'update']);
    });
});

<?php

use App\Http\Controllers\Api\AdminAboutController;
use App\Http\Controllers\Api\AdminAppController;
use App\Http\Controllers\Api\AdminAuthController;
use App\Http\Controllers\Api\AdminBannerController;
use App\Http\Controllers\Api\AdminCategoryController;
use App\Http\Controllers\Api\AdminContributorController;
use App\Http\Controllers\Api\AdminNoticeController;
use App\Http\Controllers\Api\AdminUserController;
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

        Route::get('notice', [AdminNoticeController::class, 'show']);
        Route::put('notice', [AdminNoticeController::class, 'update']);

        Route::get('about', [AdminAboutController::class, 'show']);
        Route::put('about', [AdminAboutController::class, 'update']);

        Route::get('contributors', [AdminContributorController::class, 'index']);
        Route::post('contributors', [AdminContributorController::class, 'store']);
        Route::put('contributors/{id}', [AdminContributorController::class, 'update'])->whereNumber('id');
        Route::delete('contributors/{id}', [AdminContributorController::class, 'destroy'])->whereNumber('id');

        Route::get('users', [AdminUserController::class, 'index']);
        Route::put('users/{id}', [AdminUserController::class, 'update'])->whereNumber('id');
        Route::delete('users/{id}', [AdminUserController::class, 'destroy'])->whereNumber('id');
    });
});

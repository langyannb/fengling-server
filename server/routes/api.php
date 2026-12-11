<?php

use App\Http\Controllers\Api\AdminAuthController;
use App\Http\Controllers\Api\AdminAppController;
use Illuminate\Support\Facades\Route;

Route::prefix('admin')->group(function () {
    Route::post('login', [AdminAuthController::class, 'login']);

    Route::middleware('admin.token')->group(function () {
        Route::get('me', [AdminAuthController::class, 'me']);
        Route::get('apps', [AdminAppController::class, 'index']);
        Route::get('categories', [AdminAppController::class, 'categories']);
        Route::get('apps/{id}', [AdminAppController::class, 'show'])->whereNumber('id');
        Route::put('apps/{id}', [AdminAppController::class, 'update'])->whereNumber('id');
        Route::post('upload', [AdminAppController::class, 'upload']);
    });
});

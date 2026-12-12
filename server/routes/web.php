<?php

use App\Support\Settings;
use Illuminate\Support\Facades\Route;

Route::get('/', function () {
    return view('welcome');
});

// 客户端公开配置（60 秒缓存），不含敏感信息
Route::get('/config.json', function () {
    return response()
        ->json(Settings::publicConfig())
        ->header('Cache-Control', 'public, max-age=60');
})->withoutMiddleware([
    Illuminate\Session\Middleware\StartSession::class,
    Illuminate\Cookie\Middleware\EncryptCookies::class,
    Illuminate\Cookie\Middleware\AddQueuedCookiesToResponse::class,
    Illuminate\View\Middleware\ShareErrorsFromSession::class,
    Illuminate\Foundation\Http\Middleware\ValidateCsrfToken::class,
    Illuminate\Foundation\Http\Middleware\PreventRequestForgery::class,
]);

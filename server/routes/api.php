<?php

use App\Http\Controllers\Api\AdminAboutController;
use App\Http\Controllers\Api\AdminAppController;
use App\Http\Controllers\Api\AdminAuthController;
use App\Http\Controllers\Api\AdminBannerController;
use App\Http\Controllers\Api\AdminCategoryController;
use App\Http\Controllers\Api\AdminCommentController;
use App\Http\Controllers\Api\AdminContributorController;
use App\Http\Controllers\Api\AdminCrashReportController;
use App\Http\Controllers\Api\AdminDashboardController;
use App\Http\Controllers\Api\AdminHarmReportController;
use App\Http\Controllers\Api\AdminInviteController;
use App\Http\Controllers\Api\AdminGroupController;
use App\Http\Controllers\Api\AdminGroupMessageController;
use App\Http\Controllers\Api\AdminLotteryController;
use App\Http\Controllers\Api\AdminNotificationController;
use App\Http\Controllers\Api\AdminPanLinkController;
use App\Http\Controllers\Api\AdminPlayerController;
use App\Http\Controllers\Api\AdminOrderController;
use App\Http\Controllers\Api\AdminPmController;
use App\Http\Controllers\Api\AdminPointsController;
use App\Http\Controllers\Api\AdminSettingsController;
use App\Http\Controllers\Api\AdminTagController;
use App\Http\Controllers\Api\AdminProductController;
use App\Http\Controllers\Api\AdminTaskController;
use App\Http\Controllers\Api\AdminUcController;
use App\Http\Controllers\Api\AdminVideoMessageController;
use App\Http\Controllers\Api\AdminNoticeController;
use App\Http\Controllers\Api\AdminUserController;
use App\Http\Controllers\Api\AdminVersionController;
use App\Http\Controllers\Api\InviteController;
use App\Http\Controllers\Api\OrderController;
use App\Http\Controllers\Api\PaymentController;
use App\Http\Controllers\Api\PointsController;
use App\Http\Controllers\Api\ProductController;
use App\Http\Controllers\Api\TaskController;
use Illuminate\Support\Facades\Route;

// 客户端积分 / 签到（Bearer users.token，与旧站共用）
Route::middleware('user.token')->prefix('points')->group(function () {
    Route::get('/', [PointsController::class, 'index']);
    Route::post('checkin', [PointsController::class, 'checkin']);
    Route::get('logs', [PointsController::class, 'logs']);
});

Route::middleware('user.token')->prefix('invite')->group(function () {
    Route::get('/', [InviteController::class, 'show']);
    Route::post('bind', [InviteController::class, 'bind']);
});

Route::middleware('user.token')->prefix('tasks')->group(function () {
    Route::get('/', [TaskController::class, 'index']);
    Route::post('{key}/claim', [TaskController::class, 'claim'])->where('key', '[A-Za-z0-9_]+');
});

Route::get('products', [ProductController::class, 'index']);

Route::middleware('user.token')->group(function () {
    Route::post('exchange', [ProductController::class, 'exchange']);
    Route::get('orders', [OrderController::class, 'index']);
    Route::post('orders', [OrderController::class, 'store']);
    Route::get('orders/{orderNo}', [OrderController::class, 'show']);
});

// 易支付异步通知：GET/POST，无鉴权，靠 sign 验签
Route::match(['get', 'post'], 'pay/notify', [PaymentController::class, 'notify']);

Route::prefix('admin')->group(function () {
    Route::post('login', [AdminAuthController::class, 'login']);

    Route::middleware('admin.token')->group(function () {
        Route::get('me', [AdminAuthController::class, 'me']);
        Route::get('dashboard', [AdminDashboardController::class, 'index']);

        Route::get('apps', [AdminAppController::class, 'index']);
        Route::get('apps/{id}', [AdminAppController::class, 'show'])->whereNumber('id');
        Route::put('apps/{id}', [AdminAppController::class, 'update'])->whereNumber('id');
        Route::get('category-options', [AdminAppController::class, 'categories']);
        Route::get('apps/{id}/links', [AdminPanLinkController::class, 'index'])->whereNumber('id');
        Route::post('apps/{id}/links', [AdminPanLinkController::class, 'store'])->whereNumber('id');
        Route::put('apps/{id}/links/{linkId}', [AdminPanLinkController::class, 'update'])->whereNumber('id')->whereNumber('linkId');
        Route::delete('apps/{id}/links/{linkId}', [AdminPanLinkController::class, 'destroy'])->whereNumber('id')->whereNumber('linkId');

        Route::get('comments', [AdminCommentController::class, 'index']);
        Route::delete('comments/{id}', [AdminCommentController::class, 'destroy'])->whereNumber('id');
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

        Route::get('groups', [AdminGroupController::class, 'index']);
        Route::put('groups/{id}', [AdminGroupController::class, 'update'])->whereNumber('id');
        Route::delete('groups/{id}', [AdminGroupController::class, 'destroy'])->whereNumber('id');
        Route::get('groups/{id}/members', [AdminGroupController::class, 'members'])->whereNumber('id');
        Route::delete('groups/{id}/members/{userId}', [AdminGroupController::class, 'removeMember'])
            ->whereNumber('id')->whereNumber('userId');

        Route::get('group-messages', [AdminGroupMessageController::class, 'index']);
        Route::post('group-messages/clear', [AdminGroupMessageController::class, 'clear']);
        Route::delete('group-messages/{id}', [AdminGroupMessageController::class, 'destroy'])->whereNumber('id');

        Route::get('pms', [AdminPmController::class, 'index']);
        Route::delete('pms/{id}', [AdminPmController::class, 'destroy'])->whereNumber('id');
        Route::get('pms/{id}/messages', [AdminPmController::class, 'messages'])->whereNumber('id');
        Route::delete('pms/{id}/messages/{messageId}', [AdminPmController::class, 'destroyMessage'])
            ->whereNumber('id')->whereNumber('messageId');

        Route::get('notifications', [AdminNotificationController::class, 'index']);
        Route::post('notifications', [AdminNotificationController::class, 'store']);
        Route::delete('notifications/{id}', [AdminNotificationController::class, 'destroy'])->whereNumber('id');

        Route::get('lottery/config', [AdminLotteryController::class, 'config']);
        Route::put('lottery/config', [AdminLotteryController::class, 'updateConfig']);
        Route::get('lottery/prizes', [AdminLotteryController::class, 'prizes']);
        Route::post('lottery/prizes', [AdminLotteryController::class, 'storePrize']);
        Route::put('lottery/prizes/{id}', [AdminLotteryController::class, 'updatePrize'])->whereNumber('id');
        Route::delete('lottery/prizes/{id}', [AdminLotteryController::class, 'deletePrize'])->whereNumber('id');
        Route::get('lottery/codes', [AdminLotteryController::class, 'codes']);
        Route::post('lottery/codes/import', [AdminLotteryController::class, 'importCodes']);
        Route::post('lottery/codes/clear', [AdminLotteryController::class, 'clearCodes']);
        Route::post('lottery/codes/batch-delete', [AdminLotteryController::class, 'batchDeleteCodes']);
        Route::delete('lottery/codes/{id}', [AdminLotteryController::class, 'deleteCode'])->whereNumber('id');
        Route::get('lottery/draws', [AdminLotteryController::class, 'draws']);
        Route::get('lottery/users', [AdminLotteryController::class, 'users']);
        Route::put('lottery/users/{id}/quota', [AdminLotteryController::class, 'setQuota'])->whereNumber('id');
        Route::post('lottery/users/{id}/reset-quota', [AdminLotteryController::class, 'resetQuota'])->whereNumber('id');
        Route::post('lottery/quota/all', [AdminLotteryController::class, 'setAllQuota']);
        Route::post('lottery/quota/reset-all', [AdminLotteryController::class, 'resetAllQuota']);
        Route::get('lottery/stats', [AdminLotteryController::class, 'activityStats']);
        Route::post('lottery/activity/reset', [AdminLotteryController::class, 'resetActivity']);

        Route::get('settings', [AdminSettingsController::class, 'index']);
        Route::put('settings', [AdminSettingsController::class, 'update']);
        Route::post('settings/test-mail', [AdminSettingsController::class, 'testMail']);

        Route::get('crash-reports', [AdminCrashReportController::class, 'index']);
        Route::get('crash-reports/{id}', [AdminCrashReportController::class, 'show'])->whereNumber('id');

        Route::get('harm-reports', [AdminHarmReportController::class, 'index']);
        Route::put('harm-reports/{id}', [AdminHarmReportController::class, 'update'])->whereNumber('id');

        Route::get('uc/status', [AdminUcController::class, 'status']);
        Route::post('uc/qr', [AdminUcController::class, 'qr']);
        Route::post('uc/qr/poll', [AdminUcController::class, 'qrPoll']);
        Route::post('uc/resolve', [AdminUcController::class, 'resolve']);
        Route::post('uc/import', [AdminUcController::class, 'import']);
        Route::post('uc/logout', [AdminUcController::class, 'logout']);

        Route::get('video-config', [AdminVideoMessageController::class, 'config']);
        Route::put('video-config', [AdminVideoMessageController::class, 'updateConfig']);
        Route::get('video-messages', [AdminVideoMessageController::class, 'index']);
        Route::delete('video-messages/{source}/{id}', [AdminVideoMessageController::class, 'destroy']);
        Route::get('video-usage', [AdminVideoMessageController::class, 'usage']);
        Route::post('video-clean', [AdminVideoMessageController::class, 'clean']);

        Route::get('users', [AdminUserController::class, 'index']);
        Route::put('users/{id}', [AdminUserController::class, 'update'])->whereNumber('id');
        Route::delete('users/{id}', [AdminUserController::class, 'destroy'])->whereNumber('id');
        Route::get('users/{id}/delete-preview', [AdminUserController::class, 'destroyPreview'])->whereNumber('id');
        Route::put('users/{id}/tags', [AdminUserController::class, 'setTags'])->whereNumber('id');
        Route::post('users/{id}/mute', [AdminUserController::class, 'mute'])->whereNumber('id');
        Route::post('users/{id}/unmute', [AdminUserController::class, 'unmute'])->whereNumber('id');

        Route::get('tags', [AdminTagController::class, 'index']);
        Route::post('tags/presets', [AdminTagController::class, 'store']);
        Route::delete('tags/presets/{tag}', [AdminTagController::class, 'destroy']);

        Route::get('points/users', [AdminPointsController::class, 'users']);
        Route::post('points/adjust', [AdminPointsController::class, 'adjust']);
        Route::get('points/logs', [AdminPointsController::class, 'logs']);

        Route::get('invites', [AdminInviteController::class, 'index']);
        Route::get('tasks', [AdminTaskController::class, 'index']);
        Route::post('tasks', [AdminTaskController::class, 'store']);
        Route::put('tasks/{id}', [AdminTaskController::class, 'update'])->whereNumber('id');
        Route::delete('tasks/{id}', [AdminTaskController::class, 'destroy'])->whereNumber('id');

        Route::get('products', [AdminProductController::class, 'index']);
        Route::post('products', [AdminProductController::class, 'store']);
        Route::put('products/{id}', [AdminProductController::class, 'update'])->whereNumber('id');
        Route::delete('products/{id}', [AdminProductController::class, 'destroy'])->whereNumber('id');

        Route::get('orders', [AdminOrderController::class, 'index']);
        Route::post('orders/{orderNo}/fulfill', [AdminOrderController::class, 'fulfill']);
        Route::post('orders/{orderNo}/close', [AdminOrderController::class, 'close']);

        Route::get('player/api', [AdminPlayerController::class, 'apiConfig']);
        Route::put('player/api', [AdminPlayerController::class, 'saveApiConfig']);
        Route::get('player/report-key', [AdminPlayerController::class, 'reportKey']);
        Route::put('player/report-key', [AdminPlayerController::class, 'saveReportKey']);
        Route::post('player/cache', [AdminPlayerController::class, 'cacheSet']);
        Route::delete('player/cache/{qiuId}', [AdminPlayerController::class, 'cacheDelete']);
    });
});

<?php

use App\Http\Controllers\Api\AdminAboutController;
use App\Http\Controllers\Api\AdminAppController;
use App\Http\Controllers\Api\AdminAuthController;
use App\Http\Controllers\Api\AdminBannerController;
use App\Http\Controllers\Api\AdminCategoryController;
use App\Http\Controllers\Api\AdminCommentController;
use App\Http\Controllers\Api\AdminContributorController;
use App\Http\Controllers\Api\AdminCrashReportController;
use App\Http\Controllers\Api\AdminHarmReportController;
use App\Http\Controllers\Api\AdminGroupController;
use App\Http\Controllers\Api\AdminGroupMessageController;
use App\Http\Controllers\Api\AdminLotteryController;
use App\Http\Controllers\Api\AdminNotificationController;
use App\Http\Controllers\Api\AdminPanLinkController;
use App\Http\Controllers\Api\AdminPmController;
use App\Http\Controllers\Api\AdminSettingsController;
use App\Http\Controllers\Api\AdminUcController;
use App\Http\Controllers\Api\AdminVideoMessageController;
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

        Route::get('group-messages', [AdminGroupMessageController::class, 'index']);
        Route::delete('group-messages/{id}', [AdminGroupMessageController::class, 'destroy'])->whereNumber('id');

        Route::get('pms', [AdminPmController::class, 'index']);
        Route::get('pms/{id}/messages', [AdminPmController::class, 'messages'])->whereNumber('id');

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

        Route::get('users', [AdminUserController::class, 'index']);
        Route::put('users/{id}', [AdminUserController::class, 'update'])->whereNumber('id');
        Route::delete('users/{id}', [AdminUserController::class, 'destroy'])->whereNumber('id');
    });
});

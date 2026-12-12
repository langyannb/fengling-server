<?php
/**
 * 一次性初始化 settings 表：把旧站/旧 key 的真实值搬进新「系统设置」。
 * 幂等：key 已存在且值非空就跳过，空值才补。
 * 用法（容器内，SMTP 走环境变量，不打印密码）：
 *   SMTP_HOST=... SMTP_PORT=465 SMTP_USER=... SMTP_PASS=... \
 *   SMTP_FROM_NAME=... php scripts/init-settings.php
 */
require __DIR__.'/../vendor/autoload.php';

$app = require __DIR__.'/../bootstrap/app.php';
$app->make(Illuminate\Contracts\Console\Kernel::class)->bootstrap();

use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Crypt;
use Illuminate\Support\Facades\DB;

$env = static fn (string $key, string $default = ''): string => (string) (getenv($key) ?: $default);

$json = static function (string $key): array {
    $raw = DB::table('settings')->where('key', $key)->value('value');
    $data = json_decode((string) $raw, true);

    return is_array($data) ? $data : [];
};

$about = $json('about_config');
$video = $json('video_config');
$lottery = $json('lottery_config');

$str = static fn (array $data, string $key): string => isset($data[$key]) && is_scalar($data[$key]) ? trim((string) $data[$key]) : '';
$bit = static fn (array $data, string $key): string => array_key_exists($key, $data) ? (empty($data[$key]) ? '0' : '1') : '';

$siteName = $str($about, 'app_name') ?: '风铃分享库';
$contactEmail = (string) (DB::table('settings')->where('key', 'mail.from_address')->value('value')
    ?: $env('SMTP_FROM_ADDRESS', $env('SMTP_USER')));

$candidates = [
    'site.site_name' => $siteName,
    'site.site_url' => 'http://43.248.184.131:9845',
    'site.contact_email' => $contactEmail,

    'register.enabled' => '1',
    'register.require_email' => '1',
    'register.require_captcha' => '1',

    'security.captcha_enabled' => '1',
    'security.login_max_attempts' => '0',
    'security.login_lock_seconds' => '0',
    'security.send_code_interval' => '60',
    'security.send_code_daily' => '10',
    'security.send_code_ip_hourly' => '20',

    'feature.video_enabled' => $bit($video, 'enabled'),
    'feature.lottery_enabled' => $bit($lottery, 'enabled'),
    'feature.comments_enabled' => '1',
    'feature.social_enabled' => '1',
    'feature.harm_report_enabled' => '1',

    'upload.image_max_mb' => '10',
    'upload.apk_max_mb' => '200',
    'upload.image_max_width' => '1600',
    'upload.image_quality' => '80',
    'upload.video_max_mb' => isset($video['max_mb']) ? (string) max(0, (int) $video['max_mb']) : '',
    'upload.video_total_mb' => '600',
    'upload.video_keep_days' => '0',

    'mail.enabled' => '1',
    'mail.host' => $env('SMTP_HOST'),
    'mail.port' => $env('SMTP_PORT', '465'),
    'mail.secure' => $env('SMTP_SECURE', 'ssl'),
    'mail.username' => $env('SMTP_USER'),
    'mail.from_address' => $env('SMTP_FROM_ADDRESS', $env('SMTP_USER')),
    'mail.from_name' => $env('SMTP_FROM_NAME', '风铃分享库'),

    // 客户端原先写死的值，旧站 about_config 没配时用这里兜底
    'links.app_name' => $str($about, 'app_name') ?: '风铃分享库',
    'links.intro' => $str($about, 'intro'),
    'links.qq_group' => $str($about, 'qq_group'),
    'links.qq_channel' => $str($about, 'qq_channel'),
    // qq_url 需腾讯生成的加群链接，群号在 links.qq_group；无官方链接就留空
    'links.qq_url' => $str($about, 'qq_url'),
    'links.website' => $str($about, 'website'),
    'links.github' => $str($about, 'github') ?: 'https://github.com/langyannb/fengling-share',
    'links.feedback' => $str($about, 'feedback') ?: 'https://github.com/langyannb/fengling-share/issues',
    'links.donate' => $str($about, 'donate'),
    'links.banner_text' => $str($about, 'banner_text') ?: '风铃分享库',
    'links.banner_sub' => $str($about, 'banner_sub') ?: '软件分享库 · Flutter 客户端',
];

$filled = [];
$kept = [];
$blank = [];

foreach ($candidates as $key => $value) {
    if ($value === '') {
        $blank[] = $key;
        continue;
    }

    $existing = DB::table('settings')->where('key', $key)->value('value');

    if ($existing !== null && trim((string) $existing) !== '') {
        $kept[] = $key;
        continue;
    }

    DB::table('settings')->updateOrInsert(
        ['key' => $key],
        ['value' => $value, 'updated_at' => now()],
    );
    $filled[] = $key;
}

// 敏感项：只写密文，不打印明文
$password = $env('SMTP_PASS');
$existing = DB::table('settings')->where('key', 'mail.password')->value('value');

if ($password !== '' && ($existing === null || trim((string) $existing) === '')) {
    DB::table('settings')->updateOrInsert(
        ['key' => 'mail.password'],
        ['value' => Crypt::encryptString($password), 'updated_at' => now()],
    );
    $filled[] = 'mail.password';
} else {
    $kept[] = 'mail.password';
}

Cache::forget('admin.settings.v1');
Cache::forget('admin.settings.legacy');

printf("filled %d:\n  %s\n", count($filled), implode("\n  ", $filled));
printf("kept %d:\n  %s\n", count($kept), implode("\n  ", $kept));
printf("blank (无旧值, 不写) %d:\n  %s\n", count($blank), implode("\n  ", $blank));

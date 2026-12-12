<?php

namespace App\Support;

use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Crypt;
use Illuminate\Support\Facades\DB;

/**
 * settings 表的分组读写：键格式 `group.field`，带默认值与类型转换。
 */
class Settings
{
    private const CACHE_KEY = 'admin.settings.v1';

    /** group => field => [type, default] */
    public const SCHEMA = [
        'site' => [
            'site_name' => ['string', '风铃分享库'],
            'site_logo' => ['string', ''],
            'site_url' => ['string', 'http://43.248.184.131:9845'],
            'icp' => ['string', ''],
            'footer_text' => ['string', ''],
            'contact_email' => ['string', ''],
            'min_app_version' => ['string', ''],
            'maintenance_message' => ['string', ''],
        ],
        'register' => [
            'enabled' => ['bool', true],
            'require_email' => ['bool', true],
            'require_captcha' => ['bool', true],
            'invite_policy' => ['string', 'optional'],
            'default_role' => ['string', 'user'],
            'username_min' => ['int', 3],
            'username_max' => ['int', 20],
            'password_min' => ['int', 6],
        ],
        'mail' => [
            'enabled' => ['bool', false],
            'host' => ['string', ''],
            'port' => ['int', 465],
            'secure' => ['string', 'ssl'],
            'username' => ['string', ''],
            'password' => ['secret', ''],
            'from_address' => ['string', ''],
            'from_name' => ['string', '风铃分享库'],
        ],
        'security' => [
            'captcha_enabled' => ['bool', true],
            'login_max_attempts' => ['int', 0],
            'login_lock_seconds' => ['int', 0],
            'send_code_interval' => ['int', 60],
            'send_code_daily' => ['int', 10],
            'send_code_ip_hourly' => ['int', 20],
            'email_code_ttl_minutes' => ['int', 5],
            'captcha_ttl_seconds' => ['int', 180],
        ],
        'points' => [
            'checkin_enabled' => ['bool', true],
            'checkin_base' => ['int', 10],
            'checkin_streak_bonus' => ['int', 2],
            'checkin_max_bonus' => ['int', 50],
            'invite_inviter' => ['int', 50],
            'invite_invitee' => ['int', 30],
            'invite_ip_limit' => ['int', 5],
            'invite_daily_cap' => ['int', 20],
            'invite_bind_days' => ['int', 7],
            'signup_quota' => ['int', 1],
            'per_yuan' => ['int', 100],
        ],
        'lottery' => [
            'show_stock' => ['bool', false],
        ],
        'payment' => [
            'enabled' => ['bool', false],
            'mode' => ['string', 'api'],
            'pid' => ['string', '10001'],
            'key' => ['secret', ''],
            'gateway' => ['string', 'https://zf.xiao-jie.cn/xpay/epay/submit.php'],
            'methods' => ['string', 'alipay,wxpay'],
            'notify_url' => ['string', 'http://43.248.184.131:9851/api/pay/notify'],
            'return_url' => ['string', 'http://43.248.184.131:9851/'],
            'allow_custom_amount' => ['bool', true],
            'min_amount_cents' => ['int', 100],
            'max_amount_cents' => ['int', 100000],
        ],
        'upload' => [
            'image_max_mb' => ['int', 10],
            'image_max_width' => ['int', 1600],
            'image_quality' => ['int', 82],
            'apk_max_mb' => ['int', 200],
            'video_max_mb' => ['int', 100],
            'video_total_mb' => ['int', 600],
            'video_keep_days' => ['int', 0],
            'video_max_duration' => ['int', 3600],
        ],
        'content' => [
            'comment_max_length' => ['int', 1000],
            'chat_max_length' => ['int', 500],
            'nickname_max' => ['int', 20],
            'bio_max' => ['int', 100],
            'group_name_max' => ['int', 20],
            'group_desc_max' => ['int', 100],
            'group_notice_max' => ['int', 500],
            'notice_max' => ['int', 5000],
            'tag_max' => ['int', 10],
        ],
        'feature' => [
            'video_enabled' => ['bool', true],
            'comments_enabled' => ['bool', true],
            'comments_need_review' => ['bool', false],
            'lottery_enabled' => ['bool', true],
            'social_enabled' => ['bool', true],
            'harm_report_enabled' => ['bool', true],
            'download_requires_login' => ['bool', false],
        ],
        'links' => [
            'qq_group' => ['string', ''],
            'qq_channel' => ['string', ''],
            'qq_url' => ['string', ''],
            'website' => ['string', ''],
            'github' => ['string', ''],
            'feedback' => ['string', ''],
            'donate' => ['string', ''],
            'banner_text' => ['string', ''],
            'banner_sub' => ['string', ''],
            'app_name' => ['string', ''],
            'intro' => ['string', ''],
        ],
    ];

    public static function keys(): array
    {
        $keys = [];

        foreach (self::SCHEMA as $group => $fields) {
            foreach (array_keys($fields) as $field) {
                $keys[] = "{$group}.{$field}";
            }
        }

        return $keys;
    }

    /** 全部分组，secret 字段返回空串（脱敏） */
    public static function all(): array
    {
        $rows = Cache::remember(self::CACHE_KEY, 60, function () {
            return DB::table('settings')
                ->whereIn('key', self::keys())
                ->pluck('value', 'key')
                ->all();
        });

        // 首次启用新设置页时，从旧配置回退默认值（保存后以 settings.* 为准）
        $legacy = Cache::remember('admin.settings.legacy', 60, function () {
            $value = fn (string $key) => json_decode((string) DB::table('settings')->where('key', $key)->value('value'), true) ?: [];

            return ['about' => $value('about_config'), 'video' => $value('video_config'), 'lottery' => $value('lottery_config')];
        });

        $result = [];

        foreach (self::SCHEMA as $group => $fields) {
            foreach ($fields as $field => [$type, $default]) {
                $key = "{$group}.{$field}";
                $raw = $rows[$key] ?? null;

                if ($raw === null) {
                    $raw = self::legacyValue($legacy, $group, $field);
                }

                if ($type === 'secret') {
                    $result[$group][$field] = '';
                    continue;
                }

                $result[$group][$field] = self::cast($raw, $type) ?? $default;
            }
        }

        $result['_meta'] = [
            'mail_password_configured' => isset($rows['mail.password']) && $rows['mail.password'] !== '',
            'payment_key_configured' => isset($rows['payment.key']) && $rows['payment.key'] !== '',
        ];

        return $result;
    }

    public static function get(string $key, mixed $default = null): mixed
    {
        [$group, $field] = explode('.', $key, 2);
        $schema = self::SCHEMA[$group][$field] ?? null;

        if (! $schema) {
            return $default;
        }

        $value = self::all()[$group][$field] ?? $schema[1];

        return $value ?? $default;
    }

    /** 只写 schema 内的键；secret 非空才覆盖 */
    public static function setMany(array $payload): void
    {
        $now = now();

        foreach (self::SCHEMA as $group => $fields) {
            foreach ($fields as $field => [$type, $default]) {
                if (! array_key_exists($field, $payload[$group] ?? [])) {
                    continue;
                }

                $value = $payload[$group][$field];

                if ($type === 'secret') {
                    if (is_string($value) && trim($value) !== '') {
                        self::put("{$group}.{$field}", Crypt::encryptString(trim($value)));
                    }
                    continue;
                }

                if ($type === 'bool') {
                    $value = $value ? '1' : '0';
                } elseif ($type === 'int') {
                    $value = (string) max(0, (int) $value);
                } else {
                    $value = (string) $value;
                }

                self::put("{$group}.{$field}", $value);
            }
        }

        Cache::forget(self::CACHE_KEY);
    }

    /** 解密后的邮件密码（仅发送时用） */
    public static function mailPassword(): string
    {
        $row = DB::table('settings')->where('key', 'mail.password')->first();

        if (! $row || $row->value === '') {
            return '';
        }

        try {
            return Crypt::decryptString($row->value);
        } catch (\Throwable) {
            return '';
        }
    }

    /** 解密后的易支付商户密钥 */
    public static function paymentKey(): string
    {
        $row = DB::table('settings')->where('key', 'payment.key')->first();

        if (! $row || $row->value === '') {
            return '';
        }

        try {
            return Crypt::decryptString($row->value);
        } catch (\Throwable) {
            return '';
        }
    }

    /** 公开给客户端的配置（不含敏感信息） */
    public static function publicConfig(): array
    {
        $all = self::all();
        $siteUrl = rtrim((string) $all['site']['site_url'], '/');

        return [
            'api_base' => $siteUrl !== '' ? $siteUrl.'/api.php' : '',
            'site_name' => $all['site']['site_name'],
            'site_logo' => $all['site']['site_logo'],
            'site_url' => $all['site']['site_url'],
            'icp' => $all['site']['icp'],
            'footer_text' => $all['site']['footer_text'],
            'contact_email' => $all['site']['contact_email'],
            'min_app_version' => $all['site']['min_app_version'],
            'maintenance_message' => $all['site']['maintenance_message'],
            'register' => [
                'enabled' => $all['register']['enabled'],
                'require_email' => $all['register']['require_email'],
                'require_captcha' => $all['register']['require_captcha'],
                'invite_policy' => $all['register']['invite_policy'],
                'username_min' => $all['register']['username_min'],
                'username_max' => $all['register']['username_max'],
                'password_min' => $all['register']['password_min'],
            ],
            'feature' => [
                'video_enabled' => $all['feature']['video_enabled'],
                'comments_enabled' => $all['feature']['comments_enabled'],
                'comments_need_review' => $all['feature']['comments_need_review'],
                'lottery_enabled' => $all['feature']['lottery_enabled'],
                'social_enabled' => $all['feature']['social_enabled'],
                'harm_report_enabled' => $all['feature']['harm_report_enabled'],
                'download_requires_login' => $all['feature']['download_requires_login'],
            ],
            'upload' => [
                'image_max_mb' => $all['upload']['image_max_mb'],
                'apk_max_mb' => $all['upload']['apk_max_mb'],
                'video_max_mb' => $all['upload']['video_max_mb'],
                'video_total_mb' => $all['upload']['video_total_mb'],
                'video_keep_days' => $all['upload']['video_keep_days'],
                'video_max_duration' => $all['upload']['video_max_duration'],
            ],
            'content' => [
                'comment_max_length' => $all['content']['comment_max_length'],
                'chat_max_length' => $all['content']['chat_max_length'],
                'nickname_max' => $all['content']['nickname_max'],
                'bio_max' => $all['content']['bio_max'],
                'group_name_max' => $all['content']['group_name_max'],
                'group_desc_max' => $all['content']['group_desc_max'],
                'group_notice_max' => $all['content']['group_notice_max'],
            ],
            'payment' => [
                'enabled' => $all['payment']['enabled'],
                'mode' => $all['payment']['mode'],
                'methods' => $all['payment']['methods'],
                'allow_custom_amount' => $all['payment']['allow_custom_amount'],
                'min_amount_cents' => $all['payment']['min_amount_cents'],
                'max_amount_cents' => $all['payment']['max_amount_cents'],
            ],
            'points' => [
                'per_yuan' => $all['points']['per_yuan'],
            ],
            'lottery' => [
                'show_stock' => $all['lottery']['show_stock'],
            ],
            'links' => $all['links'],
            'notice' => self::notice(),
        ];
    }

    /** 公告配置：沿用旧 JSON 键 notice，content 对外统一输出纯文本 */
    public static function notice(): array
    {
        $row = DB::table('settings')->where('key', 'notice')->value('value');
        $data = json_decode((string) $row, true);
        $data = is_array($data) ? $data : [];

        return [
            'content' => self::toPlainText((string) ($data['content'] ?? '')),
            'mode' => (string) ($data['mode'] ?? 'every'),
            'enabled' => (bool) ($data['enabled'] ?? false),
        ];
    }

    /** HTML 转纯文本：块级标签转换行，解码实体，压缩连续空行 */
    public static function toPlainText(string $html): string
    {
        if (str_contains($html, '<')) {
            $html = preg_replace('/<(script|style)\b[^>]*>.*?<\/\1>/is', '', $html) ?? $html;
            $html = preg_replace('/<br\s*\/?>/i', "\n", $html) ?? $html;
            $html = preg_replace('/<\/(p|div|h[1-6]|li|tr|section|article|blockquote)>/i', "\n", $html) ?? $html;
            $html = preg_replace('/<li[^>]*>/i', '• ', $html) ?? $html;
            $html = strip_tags($html);
        }

        $text = html_entity_decode($html, ENT_QUOTES | ENT_HTML5, 'UTF-8');
        $text = str_replace(["\r\n", "\r"], "\n", $text);
        $lines = array_map(fn ($line) => rtrim($line), explode("\n", $text));
        $text = implode("\n", $lines);

        return trim(preg_replace('/\n{3,}/', "\n\n", $text) ?? $text);
    }

    private static function legacyValue(array $legacy, string $group, string $field): ?string
    {
        if ($group === 'links') {
            $value = $legacy['about'][$field] ?? null;

            return $value === null ? null : (string) $value;
        }

        if ($group === 'upload') {
            $fieldMap = ['video_max_mb' => 'max_mb', 'video_total_mb' => 'total_limit_mb', 'video_keep_days' => 'keep_days'];
            $legacyKey = $fieldMap[$field] ?? null;
            $value = $legacyKey ? ($legacy['video'][$legacyKey] ?? null) : null;

            return $value === null ? null : (string) $value;
        }

        if ($group === 'feature' && $field === 'video_enabled' && array_key_exists('enabled', $legacy['video'] ?? [])) {
            return $legacy['video']['enabled'] ? '1' : '0';
        }

        if ($group === 'feature' && $field === 'lottery_enabled' && array_key_exists('enabled', $legacy['lottery'] ?? [])) {
            return $legacy['lottery']['enabled'] ? '1' : '0';
        }

        return null;
    }

    private static function put(string $key, string $value): void
    {
        DB::table('settings')->updateOrInsert(
            ['key' => $key],
            ['value' => $value, 'updated_at' => now()],
        );
    }

    private static function cast(?string $raw, string $type): mixed
    {
        if ($raw === null) {
            return null;
        }

        return match ($type) {
            'bool' => $raw === '1' || $raw === 'true',
            'int' => (int) $raw,
            default => $raw,
        };
    }
}

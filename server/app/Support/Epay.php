<?php

namespace App\Support;

class Epay
{
    public static function config(): array
    {
        return [
            'enabled' => (bool) Settings::get('payment.enabled', false),
            'mode' => (string) Settings::get('payment.mode', 'api'),
            'pid' => (string) Settings::get('payment.pid', '10001'),
            'gateway' => (string) Settings::get('payment.gateway', 'https://zf.xiao-jie.cn/xpay/epay/submit.php'),
            'methods' => array_values(array_filter(array_map('trim', explode(',', (string) Settings::get('payment.methods', 'alipay,wxpay'))))),
            'notify_url' => (string) Settings::get('payment.notify_url', 'http://43.248.184.131:9851/api/pay/notify'),
            'return_url' => (string) Settings::get('payment.return_url', 'http://43.248.184.131:9851/'),
            'allow_custom_amount' => (bool) Settings::get('payment.allow_custom_amount', true),
            'min_amount_cents' => max(1, (int) Settings::get('payment.min_amount_cents', 100)),
            'max_amount_cents' => max(1, (int) Settings::get('payment.max_amount_cents', 100000)),
            'key' => Settings::paymentKey(),
        ];
    }

    /** 易支付签名：去 sign/sign_type 与空值，key 字典序，末尾拼商户密钥，MD5 小写 */
    public static function sign(array $params, string $key): string
    {
        unset($params['sign'], $params['sign_type']);

        $params = array_filter($params, fn ($value) => $value !== '' && $value !== null);
        ksort($params);

        $pairs = [];
        foreach ($params as $name => $value) {
            $pairs[] = $name.'='.$value;
        }

        return md5(implode('&', $pairs).$key);
    }

    public static function verify(array $params, string $key): bool
    {
        if ($key === '' || empty($params['sign'])) {
            return false;
        }

        return hash_equals(self::sign($params, $key), strtolower((string) $params['sign']));
    }

    public static function submitParams(object $order, string $productName, string $payType): array
    {
        $config = self::config();
        $params = [
            'pid' => $config['pid'],
            'type' => $payType,
            'out_trade_no' => (string) $order->order_no,
            'notify_url' => $config['notify_url'],
            'return_url' => $config['return_url'],
            'name' => $productName,
            'money' => number_format($order->money_cents / 100, 2, '.', ''),
            'sitename' => (string) Settings::get('site.site_name', '风铃分享库'),
            'sign_type' => 'MD5',
        ];
        $params['sign'] = self::sign($params, $config['key']);

        return $params;
    }

    /** API 支付（mapi.php）请求参数 */
    public static function apiParams(object $order, string $productName, string $payType, string $clientIp): array
    {
        $config = self::config();
        $params = [
            'pid' => $config['pid'],
            'type' => $payType,
            'out_trade_no' => (string) $order->order_no,
            'notify_url' => $config['notify_url'],
            'return_url' => $config['return_url'],
            'name' => $productName,
            'money' => number_format($order->money_cents / 100, 2, '.', ''),
            'clientip' => $clientIp,
            'device' => 'mobile',
            'sign_type' => 'MD5',
        ];
        $params['sign'] = self::sign($params, $config['key']);

        return $params;
    }

    public static function apiUrl(): string
    {
        $gateway = self::config()['gateway'];

        return str_contains($gateway, 'submit.php')
            ? str_replace('submit.php', 'mapi.php', $gateway)
            : rtrim($gateway, '/').'/mapi.php';
    }
}

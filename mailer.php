<?php
// 风铃分享库 - 极简 SMTP 邮件发送 (纯 PHP, 无 composer 依赖)
// 配置来源: 后台「系统设置 - 邮件」(settings 表 mail.*) 优先;
// 没启用或没配全时回退到 config.php 的 SMTP_* 常量。
//   define('SMTP_HOST', 'smtp.qq.com');
//   define('SMTP_PORT', 465);          // 465=SSL
//   define('SMTP_USER', 'xxx@qq.com');
//   define('SMTP_PASS', '授权码');      // 不是登录密码
//   define('SMTP_FROM_NAME', '风铃分享库');
//   define('LARAVEL_APP_KEY', 'base64:...'); // 仅用于解 settings 里由 Laravel Crypt 加密的 mail.password

class Mailer
{
    /** 当前生效的 SMTP 配置: [host, port, secure, user, pass, from_address, from_name] */
    private static function config(): array
    {
        $host = defined('SMTP_HOST') ? SMTP_HOST : 'smtp.qq.com';
        $port = defined('SMTP_PORT') ? (int)SMTP_PORT : 465;
        $secure = $port === 465 ? 'ssl' : '';
        $user = defined('SMTP_USER') ? SMTP_USER : '';
        $pass = defined('SMTP_PASS') ? SMTP_PASS : '';
        $fromAddr = $user;
        $fromName = defined('SMTP_FROM_NAME') ? SMTP_FROM_NAME : '风铃分享库';

        // 后台开关默认关: 只有明确开启且配全才覆盖常量, 保证默认行为不变
        if (function_exists('site_settings')) {
            $s = site_settings();
            $on = isset($s['mail.enabled'])
                && in_array(strtolower(trim($s['mail.enabled'])), ['1', 'true', 'on', 'yes'], true);
            if ($on) {
                $h = trim((string)($s['mail.host'] ?? ''));
                $u = trim((string)($s['mail.username'] ?? ''));
                $p = self::decrypt((string)($s['mail.password'] ?? ''));
                if ($h !== '' && $u !== '' && $p !== '') {
                    $host = $h;
                    $port = (int)($s['mail.port'] ?? 465);
                    $sec = strtolower(trim((string)($s['mail.secure'] ?? '')));
                    $secure = $sec !== '' ? $sec : ($port === 465 ? 'ssl' : '');
                    $user = $u;
                    $pass = $p;
                    $fa = trim((string)($s['mail.from_address'] ?? ''));
                    if ($fa !== '') $fromAddr = $fa;
                    $fn = trim((string)($s['mail.from_name'] ?? ''));
                    if ($fn !== '') $fromName = $fn;
                }
            }
        }
        return [$host, $port, $secure, $user, $pass, $fromAddr, $fromName];
    }

    /** 解 Laravel Crypt::encryptString 的 payload (AES-256-CBC); 解不开时按明文处理 */
    private static function decrypt(string $payload): string
    {
        if ($payload === '') return '';
        $key = defined('LARAVEL_APP_KEY') ? (string)LARAVEL_APP_KEY
            : (defined('APP_KEY') ? (string)APP_KEY : '');
        if ($key === '') return '';
        if (strpos($key, 'base64:') === 0) $key = base64_decode(substr($key, 7));
        $json = json_decode((string)base64_decode($payload, true), true);
        if (!is_array($json) || empty($json['iv']) || empty($json['value'])) return $payload;
        $plain = openssl_decrypt(
            base64_decode((string)$json['value'], true),
            'AES-256-CBC',
            $key,
            OPENSSL_RAW_DATA,
            base64_decode((string)$json['iv'], true)
        );
        return $plain === false ? '' : $plain;
    }

    /** 发送 HTML 邮件; 失败返回 false 并把原因写进 PHP error_log */
    public static function send(string $to, string $subject, string $html): bool
    {
        if (!filter_var($to, FILTER_VALIDATE_EMAIL)) {
            error_log('[Mailer] 收件人邮箱不合法: ' . $to);
            return false;
        }
        list($host, $port, $secure, $user, $pass, $fromAddr, $fromName) = self::config();
        if ($user === '' || $pass === '') {
            error_log('[Mailer] 未配置 SMTP_USER / SMTP_PASS');
            return false;
        }

        $ctx = stream_context_create(['ssl' => [
            'verify_peer' => true, 'verify_peer_name' => true, 'SNI_enabled' => true,
        ]]);
        $fp = @stream_socket_client(
            ($secure === 'ssl' ? 'ssl://' : 'tcp://') . $host . ':' . $port,
            $errno, $errstr, 20, STREAM_CLIENT_CONNECT, $ctx
        );
        if (!$fp) {
            error_log("[Mailer] 连接失败 $host:$port ($errno) $errstr");
            return false;
        }
        stream_set_timeout($fp, 20);

        // 读一行/多行 SMTP 响应 ("250-xxx" 续行, 空格结束)
        $read = function () use ($fp): string {
            $data = '';
            while (($line = fgets($fp, 1024)) !== false) {
                $data .= $line;
                if (isset($line[3]) && $line[3] === ' ') break;
            }
            return $data;
        };
        $cmd = function (string $c, array $expect) use ($fp, $read) {
            fwrite($fp, $c . "\r\n");
            $r = $read();
            return in_array((int)substr($r, 0, 3), $expect, true) ? $r : false;
        };
        $close = function () use ($fp) { @fclose($fp); };

        $r = $read();
        if ((int)substr($r, 0, 3) !== 220) { error_log('[Mailer] 问候失败: ' . trim($r)); $close(); return false; }

        $ehlo = $_SERVER['SERVER_NAME'] ?? (gethostname() ?: 'localhost');
        if ($cmd('EHLO ' . $ehlo, [250]) === false)             { error_log('[Mailer] EHLO 失败'); $close(); return false; }
        if ($secure === 'tls') {
            if ($cmd('STARTTLS', [220]) === false)               { error_log('[Mailer] STARTTLS 被拒'); $close(); return false; }
            if (!@stream_socket_enable_crypto($fp, true, STREAM_CRYPTO_METHOD_TLS_CLIENT)) {
                error_log('[Mailer] TLS 握手失败'); $close(); return false;
            }
            if ($cmd('EHLO ' . $ehlo, [250]) === false)          { error_log('[Mailer] EHLO(2) 失败'); $close(); return false; }
        }
        if ($cmd('AUTH LOGIN', [334]) === false)                { error_log('[Mailer] AUTH LOGIN 被拒'); $close(); return false; }
        if ($cmd(base64_encode($user), [334]) === false)        { error_log('[Mailer] 用户名被拒'); $close(); return false; }
        if ($cmd(base64_encode($pass), [235]) === false)        { error_log('[Mailer] 授权码被拒 (检查 SMTP_PASS)'); $close(); return false; }
        if ($cmd('MAIL FROM:<' . $fromAddr . '>', [250]) === false) { error_log('[Mailer] MAIL FROM 失败'); $close(); return false; }
        if ($cmd('RCPT TO:<' . $to . '>', [250, 251]) === false){ error_log('[Mailer] RCPT TO 失败: ' . $to); $close(); return false; }
        if ($cmd('DATA', [354]) === false)                      { error_log('[Mailer] DATA 被拒'); $close(); return false; }

        $data = implode("\r\n", [
            'From: ' . self::encode($fromName) . ' <' . $fromAddr . '>',
            'To: <' . $to . '>',
            'Subject: ' . self::encode($subject),
            'Date: ' . date('r'),
            'Message-ID: <' . bin2hex(random_bytes(12)) . '@' . $host . '>',
            'MIME-Version: 1.0',
            'Content-Type: text/html; charset=UTF-8',
            'Content-Transfer-Encoding: base64',
            '',
            chunk_split(base64_encode($html), 76, "\r\n"),
            '.',
        ]);
        fwrite($fp, $data . "\r\n");
        $r = $read();
        if ((int)substr($r, 0, 3) !== 250) { error_log('[Mailer] 发送失败: ' . trim($r)); $close(); return false; }
        @$cmd('QUIT', [221, 250]);
        $close();
        return true;
    }

    /** 验证码邮件 (purpose: register | reset) */
    public static function sendCode(string $to, string $code, string $purpose = 'register'): bool
    {
        $title = $purpose === 'reset' ? '重置密码' : ($purpose === 'verify' ? '验证邮箱' : '注册账号');
        $html = '<div style="font-family:-apple-system,BlinkMacSystemFont,Segoe UI,Roboto,sans-serif;max-width:480px;margin:0 auto;padding:24px;">'
            . '<h2 style="color:#4C6FFF;margin:0 0 8px;">风铃分享库</h2>'
            . '<p style="color:#666;margin:0 0 24px;">你正在' . $title . '，验证码 5 分钟内有效。</p>'
            . '<div style="background:#F4F6FF;border-radius:12px;padding:20px;text-align:center;font-size:32px;font-weight:700;letter-spacing:8px;color:#4C6FFF;">' . $code . '</div>'
            . '<p style="color:#999;font-size:13px;margin:20px 0 0;">如果这不是你本人的操作，请忽略这封邮件。</p>'
            . '</div>';
        return self::send($to, '【风铃分享库】验证码 ' . $code, $html);
    }

    private static function encode(string $s): string
    {
        return '=?UTF-8?B?' . base64_encode($s) . '?=';
    }
}

<?php
// 风铃分享库 - 数据库配置模板
// 复制为 config.php 后填入真实值；config.php 不入库(见 .gitignore)
define('DB_HOST', 'localhost');
define('DB_PORT', 3306);
define('DB_NAME', 'DB_NAME_HERE');
define('DB_USER', 'DB_USER_HERE');
define('DB_PASS', 'DB_PASS_HERE');
define('DB_CHARSET', 'utf8mb4');

// JWT 密钥 (用于 token 签名)
define('APP_SECRET', 'APP_SECRET_HERE');

// ============ 公共引导函数 ============
// 说明: db()/param()/json_out() 等原先只写在服务器上的 config.php 里 (不入库),
// 仓库里缺失会让 api.php 与 tools/*.php 直接 "Call to undefined function"。
// 放在模板里, 保证每次「复制 config.example.php 为 config.php」后接口可用。

/** PDO 单例 (fetch 默认关联数组, 关闭模拟预处理) */
function db(): PDO
{
    static $pdo = null;
    if ($pdo === null) {
        $pdo = new PDO(
            'mysql:host=' . DB_HOST . ';port=' . DB_PORT . ';dbname=' . DB_NAME . ';charset=' . DB_CHARSET,
            DB_USER,
            DB_PASS,
            [
                PDO::ATTR_ERRMODE            => PDO::ERRMODE_EXCEPTION,
                PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
                PDO::ATTR_EMULATE_PREPARES   => false,
            ]
        );
    }
    return $pdo;
}

/** JSON 请求体 (php://input 只能读一次, 缓存起来) */
function request_body(): array
{
    static $body = null;
    if ($body === null) {
        $raw = file_get_contents('php://input');
        $j = $raw === '' ? null : json_decode($raw, true);
        $body = is_array($j) ? $j : [];
    }
    return $body;
}

/** 取参数: JSON body > POST > GET */
function param(string $key, $default = null)
{
    $b = request_body();
    if (array_key_exists($key, $b)) return $b[$key];
    if (array_key_exists($key, $_POST)) return $_POST[$key];
    if (array_key_exists($key, $_GET)) return $_GET[$key];
    return $default;
}

/** 统一成功响应 {code,msg,data}; $cacheSeconds>0 时下发缓存头 */
function json_out($data = null, int $code = 0, string $msg = '', int $cacheSeconds = 0): void
{
    if (!headers_sent()) {
        header('Content-Type: application/json; charset=utf-8');
        if ($cacheSeconds > 0) header('Cache-Control: public, max-age=' . $cacheSeconds);
    }
    echo json_encode(
        ['code' => $code, 'msg' => $msg, 'data' => $data],
        JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_INVALID_UTF8_SUBSTITUTE
    );
    exit;
}

/** 统一错误响应 {code,msg}; 默认业务码 1, HTTP 状态落 400 (客户端 ApiClient 依赖此约定) */
function json_error(string $msg, int $code = 1): void
{
    if (!headers_sent()) {
        http_response_code($code >= 400 && $code < 600 ? $code : 400);
        header('Content-Type: application/json; charset=utf-8');
    }
    echo json_encode(['code' => $code, 'msg' => $msg], JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
    exit;
}

/** 生成登录 token (users.token / sessions.token 均为 VARCHAR(64)) */
function make_token(): string
{
    return bin2hex(random_bytes(32));
}

/** 客户端 IP (nginx 直连 PHP-FPM 时 REMOTE_ADDR 即真实来源) */
function client_ip(): string
{
    $ip = $_SERVER['REMOTE_ADDR'] ?? '';
    if ($ip === '') $ip = $_SERVER['HTTP_X_REAL_IP'] ?? '';
    if (strpos($ip, ',') !== false) $ip = trim(explode(',', $ip)[0]);
    return substr($ip, 0, 45);
}
// ============ 雨云对象存储 (S3 兼容) ============
// api.php 会优先使用这里定义的常量; 任一为空时上传接口会直接报「对象存储未配置」。
// 生产取值示例 (换 bucket 时 6 个常量要一起改):
//   S3_ENDPOINT   https://cn-nb2.rains3.com
//   S3_BUCKET     fengling
//   S3_REGION     cn-nb2
//   S3_PUBLIC_URL https://fengling.cn-nb2.rains3.com
define('S3_ENDPOINT', 'S3_ENDPOINT_HERE');      // 形如 https://cn-nb2.rains3.com
define('S3_BUCKET', 'S3_BUCKET_HERE');          // 存储桶名
define('S3_REGION', 'S3_REGION_HERE');          // 形如 cn-nb2
define('S3_ACCESS_KEY', 'S3_ACCESS_KEY_HERE');  // Access Key (勿入库)
define('S3_SECRET_KEY', 'S3_SECRET_KEY_HERE');  // Secret Key (勿入库)
define('S3_PUBLIC_URL', 'S3_PUBLIC_URL_HERE');  // 公共读地址, 形如 https://<bucket>.<region>.rains3.com

// 图形验证码字体 (可选, 不定义时 api.php 会自动探测常见路径, 都找不到则用 GD 内置字体)
// define('CAPTCHA_FONT', '/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf');

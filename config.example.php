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

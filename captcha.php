<?php
// 大图验证码入口: 客户端 ServerConfig.CAPTCHA_URL 指向这里。
// 旧站 action=captcha 在 Go 网关里写死 280x100, 3x 屏看不清; 这里让 PHP 分支出 560x200。
// 返回与 api.php?action=captcha 完全相同的 JSON: {"code":0,"data":{"token","image","expires_in"}}
// token 仍写同一张 captcha_codes 表, send_code / email_verify_send 的校验不受影响。
define('CAPTCHA_IMAGE_SCALE', 2);
$_GET['action'] = 'captcha';
require __DIR__ . '/api.php';

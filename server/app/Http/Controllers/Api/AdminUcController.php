<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;

class AdminUcController extends Controller
{
    use ApiResponse;

    /** 只读状态：凭据由旧站 uc.php 管理，这里只展示文件信息 */
    public function status()
    {
        $file = '/data/www/flfxk/uc_auth.php';
        $exists = is_file($file);

        return $this->ok([
            'configured' => $exists,
            'cookie_len' => $exists ? (int) filesize($file) : 0,
            'updated_at' => $exists ? date('Y-m-d H:i:s', (int) filemtime($file)) : '',
            'note' => 'UC 扫码登录与解析由旧站 uc.php 维护（9845），本页只读。',
        ]);
    }
}

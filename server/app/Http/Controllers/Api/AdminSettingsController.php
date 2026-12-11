<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Api\Concerns\ApiResponse;
use App\Http\Controllers\Controller;
use App\Support\Settings;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Mail;

class AdminSettingsController extends Controller
{
    use ApiResponse;

    public function index()
    {
        return $this->ok(Settings::all());
    }

    public function update(Request $request)
    {
        $payload = $request->all();

        foreach ($payload as $group => $fields) {
            if ($group === '_meta') {
                continue;
            }

            if (! is_array($fields)) {
                return $this->fail('格式不正确');
            }
        }

        Settings::setMany($payload);

        return $this->ok(Settings::all());
    }

    public function testMail(Request $request)
    {
        $data = $request->validate([
            'to' => ['required', 'email', 'max:120'],
        ]);

        $mail = Settings::all()['mail'];
        $password = Settings::mailPassword();

        if (empty($mail['host']) || empty($mail['username'])) {
            return $this->fail('请先填写 SMTP 主机和账号');
        }

        config([
            'mail.default' => 'smtp',
            'mail.mailers.smtp.host' => $mail['host'],
            'mail.mailers.smtp.port' => (int) $mail['port'],
            'mail.mailers.smtp.encryption' => $mail['secure'] ?: null,
            'mail.mailers.smtp.username' => $mail['username'],
            'mail.mailers.smtp.password' => $password,
            'mail.from.address' => $mail['from_address'] ?: $mail['username'],
            'mail.from.name' => $mail['from_name'] ?: '风铃分享库',
        ]);

        Mail::purge('smtp');

        try {
            Mail::raw('这是一封来自风铃管理后台的测试邮件。', function ($message) use ($data) {
                $message->to($data['to'])->subject('风铃管理后台测试邮件');
            });
        } catch (\Throwable $e) {
            return $this->fail('发送失败：'.$e->getMessage());
        }

        return $this->ok(['sent' => true, 'to' => $data['to']]);
    }
}

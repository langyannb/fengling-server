<?php

namespace App\Filament\Auth;

use Filament\Auth\Pages\Login as BaseLogin;
use Filament\Forms\Components\TextInput;
use Filament\Schemas\Components\Component;

/**
 * 后台用「用户名」登录: 去掉 email 格式校验, 账号存在 users.email 里 (zjyzjy)。
 */
class Login extends BaseLogin
{
    protected function getEmailFormComponent(): Component
    {
        return TextInput::make('email')
            ->label('用户名')
            ->required()
            ->autocomplete()
            ->autofocus();
    }
}

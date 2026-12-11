<?php

namespace App\Models;

// use Illuminate\Contracts\Auth\MustVerifyEmail;
use Database\Factories\UserFactory;
use Filament\Models\Contracts\FilamentUser;
use Filament\Models\Contracts\HasName;
use Filament\Panel;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;

#[Fillable(['username', 'nickname', 'name', 'email', 'password', 'avatar', 'bio', 'tags', 'role', 'is_active'])]
#[Hidden(['password', 'token'])]
class User extends Authenticatable implements FilamentUser, HasName
{
    /** @use HasFactory<UserFactory> */
    use HasFactory, Notifiable;

    /**
     * flfxk 线上用户表就叫 users, 列与 Laravel 默认不同:
     * 没有 name / email_verified_at / remember_token, 用 username + email 登录。
     * shortcut: 没有 remember_token 列, 后台登录不能勾「记住我」; 需要时先加列。
     */
    protected $table = 'users';

    // 线上 users 表只有 created_at, 没有 updated_at
    public const UPDATED_AT = null;

    public function canAccessPanel(Panel $panel): bool
    {
        return $this->role === 'admin' && $this->is_active;
    }

    public function getFilamentName(): string
    {
        return (string) ($this->nickname ?: $this->username);
    }

    /**
     * Get the attributes that should be cast.
     *
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'password' => 'hashed',
            'is_active' => 'boolean',
            'last_login_at' => 'datetime',
        ];
    }
}

<?php

namespace Database\Seeders;

use App\Models\User;
use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\Hash;

class AdminUserSeeder extends Seeder
{
    public function run(): void
    {
        User::updateOrCreate(
            ['username' => 'zjyzjy'],
            [
                'password' => Hash::make('a13799127011'),
                'nickname' => '管理员',
                'email' => 'admin@fengling.local',
                'role' => 'admin',
                'is_active' => true,
            ],
        );
    }
}

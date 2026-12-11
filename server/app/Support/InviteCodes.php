<?php

namespace App\Support;

use App\Models\User;
use Illuminate\Support\Facades\DB;

class InviteCodes
{
    private const ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';

    public static function generate(): string
    {
        do {
            $code = '';
            for ($i = 0; $i < 8; $i++) {
                $code .= self::ALPHABET[random_int(0, strlen(self::ALPHABET) - 1)];
            }
        } while (DB::table('users')->where('invite_code', $code)->exists());

        return $code;
    }

    public static function ensure(User $user): string
    {
        if ($user->invite_code) {
            return (string) $user->invite_code;
        }

        $code = self::generate();
        DB::table('users')->where('id', $user->id)->update(['invite_code' => $code]);
        $user->invite_code = $code;

        return $code;
    }
}

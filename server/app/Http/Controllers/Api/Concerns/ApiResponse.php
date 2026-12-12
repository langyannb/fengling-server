<?php

namespace App\Http\Controllers\Api\Concerns;

trait ApiResponse
{
    protected function ok(mixed $data = null)
    {
        return response()->json(['code' => 0, 'msg' => 'ok', 'data' => $data]);
    }

    protected function fail(string $msg, int $code = 1, int $status = 200)
    {
        return response()->json(['code' => $code, 'msg' => $msg, 'data' => null], $status);
    }
}

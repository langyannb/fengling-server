<?php

namespace Tests\Unit;

use App\Support\Settings;
use PHPUnit\Framework\TestCase;

class SettingsPlainTextTest extends TestCase
{
    public function test_html_becomes_plain_text_with_line_breaks(): void
    {
        $html = '<div>第一行</div><div>第二行<br>第三行 &amp; 更多</div>';

        $this->assertSame("第一行\n第二行\n第三行 & 更多", Settings::toPlainText($html));
    }

    public function test_plain_text_is_kept_and_blank_lines_collapsed(): void
    {
        $this->assertSame("a\n\nb", Settings::toPlainText("a\n\n\n\nb"));
    }
}

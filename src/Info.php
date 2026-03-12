<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.whisk-ai.co';

    public static function getInfo(): array
    {
        return [
            'name' => 'whisk_ai_co',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Whisk AI official website backlink helper package.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}

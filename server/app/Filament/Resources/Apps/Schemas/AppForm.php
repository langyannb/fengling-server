<?php

namespace App\Filament\Resources\Apps\Schemas;

use Filament\Forms\Components\TextInput;
use Filament\Forms\Components\Textarea;
use Filament\Forms\Components\Toggle;
use Filament\Schemas\Schema;

class AppForm
{
    public static function configure(Schema $schema): Schema
    {
        return $schema
            ->components([
                TextInput::make('category_id')
                    ->numeric()
                    ->default(null),
                TextInput::make('name')
                    ->required(),
                TextInput::make('icon')
                    ->required()
                    ->default(''),
                TextInput::make('version')
                    ->required()
                    ->default(''),
                Textarea::make('description')
                    ->default(null)
                    ->columnSpanFull(),
                TextInput::make('package_name')
                    ->required()
                    ->default(''),
                TextInput::make('download_count')
                    ->required()
                    ->numeric()
                    ->default(0),
                TextInput::make('rating')
                    ->required()
                    ->numeric()
                    ->default(0.0),
                TextInput::make('sort_order')
                    ->required()
                    ->numeric()
                    ->default(0),
                Toggle::make('is_active')
                    ->required(),
            ]);
    }
}

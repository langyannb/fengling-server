<?php

namespace App\Filament\Resources\Apps\Tables;

use Filament\Actions\BulkActionGroup;
use Filament\Actions\DeleteBulkAction;
use Filament\Actions\EditAction;
use Filament\Tables\Columns\IconColumn;
use Filament\Tables\Columns\TextColumn;
use Filament\Tables\Filters\SelectFilter;
use Filament\Tables\Filters\TernaryFilter;
use Filament\Tables\Table;

class AppsTable
{
    public static function configure(Table $table): Table
    {
        return $table
            ->columns([
                TextColumn::make('name')
                    ->label('名称')
                    ->searchable()
                    ->sortable()
                    ->weight('bold'),
                TextColumn::make('category.name')
                    ->label('分类')
                    ->badge(),
                TextColumn::make('package_name')
                    ->label('包名')
                    ->searchable()
                    ->toggleable(),
                TextColumn::make('version')
                    ->label('版本')
                    ->searchable(),
                TextColumn::make('download_count')
                    ->label('下载数')
                    ->numeric()
                    ->sortable(),
                TextColumn::make('rating')
                    ->label('评分')
                    ->numeric()
                    ->sortable(),
                IconColumn::make('is_active')
                    ->label('上架')
                    ->boolean(),
                TextColumn::make('release_date')
                    ->label('发布日期')
                    ->date()
                    ->sortable()
                    ->toggleable(isToggledHiddenByDefault: true),
                TextColumn::make('sort_order')
                    ->label('排序')
                    ->numeric()
                    ->sortable()
                    ->toggleable(isToggledHiddenByDefault: true),
                TextColumn::make('updated_at')
                    ->label('更新于')
                    ->dateTime()
                    ->sortable()
                    ->toggleable(isToggledHiddenByDefault: true),
            ])
            ->stackedOnMobile()
            ->defaultSort('sort_order')
            ->filters([
                SelectFilter::make('category_id')
                    ->label('分类')
                    ->relationship('category', 'name'),
                TernaryFilter::make('is_active')
                    ->label('是否上架'),
            ])
            ->recordActions([
                EditAction::make(),
            ])
            ->toolbarActions([
                BulkActionGroup::make([
                    DeleteBulkAction::make(),
                ]),
            ]);
    }
}

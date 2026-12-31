<?php

declare(strict_types=1);

namespace ShopStream\Models;

/** Одна услуга из каталога. */
final class PublicService
{
    /**
     * @param array<string,mixed> $cost Тариф: price — цена со всеми скидками (₽): у Chat цена часа чата на русском (для другого языка ×2), у Comment — цена одного поста.
     * @param list<array{level:int,surcharge:int|float}> $levels Только у Chat: доплата к итогу заказа за уровень (1, 2, 3).
     * @param list<array{id:int,quantity:int,durationHours:int,price:int|float}> $subscriptions Только у Comment: цены подписок (только для вывода).
     * @param int|null $minVotes Только у Slay: минимальное количество голосов.
     * @param int|null $maxVotes Только у Slay: максимальное количество голосов.
     * @param string|null $endsAt Только у Slay: дата окончания голосования (ISO 8601).
     * @param list<array{id:string,title:string,category:string,contenders:list<string>}> $nominations Только у Slay: номинации.
     * @param array{key:string,name:string,variant:string}|null $group Только у TgService: группа вариантов.
     */
    public function __construct(
        public readonly int $id,
        public readonly string $platform,
        public readonly string $type,
        public readonly array $cost,
        public readonly array $levels = [],
        public readonly array $subscriptions = [],
        public readonly ?int $minVotes = null,
        public readonly ?int $maxVotes = null,
        public readonly ?string $endsAt = null,
        public readonly array $nominations = [],
        public readonly ?string $code = null,
        public readonly ?string $name = null,
        public readonly ?array $group = null,
        public readonly ?string $needs = null,
        public readonly ?string $unit = null,
        public readonly ?int $minQuantity = null,
        public readonly ?int $maxQuantity = null,
    ) {
    }

    /** @param array<string,mixed> $d */
    public static function fromArray(array $d): self
    {
        return new self(
            id: (int) $d['id'],
            platform: (string) $d['platform'],
            type: (string) $d['type'],
            cost: $d['cost'] ?? [],
            levels: $d['levels'] ?? [],
            subscriptions: $d['subscriptions'] ?? [],
            minVotes: isset($d['minVotes']) ? (int) $d['minVotes'] : null,
            maxVotes: isset($d['maxVotes']) ? (int) $d['maxVotes'] : null,
            endsAt: isset($d['endsAt']) ? (string) $d['endsAt'] : null,
            nominations: $d['nominations'] ?? [],
            code: isset($d['code']) ? (string) $d['code'] : null,
            name: isset($d['name']) ? (string) $d['name'] : null,
            group: isset($d['group']) && is_array($d['group']) ? $d['group'] : null,
            needs: isset($d['needs']) ? (string) $d['needs'] : null,
            unit: isset($d['unit']) ? (string) $d['unit'] : null,
            minQuantity: isset($d['minQuantity']) ? (int) $d['minQuantity'] : null,
            maxQuantity: isset($d['maxQuantity']) ? (int) $d['maxQuantity'] : null,
        );
    }
}

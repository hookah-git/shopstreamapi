<?php

declare(strict_types=1);

namespace ShopStream;

/**
 * Тело POST /orders/tg-services — заказ услуги Telegram
 * (просмотры, подписчики, реакции, звёзды, нейрокомменты).
 * Сумму считает сервер по тарифу и скидкам владельца ключа.
 */
final class CreateTgServiceOrderInput
{
    public function __construct(
        public readonly string $service,
        public readonly string $link,
        public readonly int $quantity,
        public readonly ?string $note = null,
        public readonly ?int $durationMin = null,
        public readonly ?string $userContext = null,
        public readonly ?string $streamerGender = null,
    ) {
    }

    /** @return array<string,mixed> */
    public function toArray(): array
    {
        $body = [
            'service' => $this->service,
            'link' => $this->link,
            'quantity' => $this->quantity,
        ];
        if ($this->note !== null) {
            $body['note'] = $this->note;
        }
        if ($this->durationMin !== null) {
            $body['durationMin'] = $this->durationMin;
        }
        if ($this->userContext !== null) {
            $body['userContext'] = $this->userContext;
        }
        if ($this->streamerGender !== null) {
            $body['streamerGender'] = $this->streamerGender;
        }

        return $body;
    }
}

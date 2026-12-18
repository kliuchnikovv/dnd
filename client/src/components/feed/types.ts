// Типы элемента ленты чата. Лента — единственная точка расширения для Мастера:
// сервер кладёт в ленту дескрипторы, клиент решает, как их нарисовать.
//
// Ключ рендерера — пара {side, kind}. side задаёт СТОРОНУ разговора (хвост пузыря,
// выравнивание), kind — СОДЕРЖАНИЕ (проза, реплика, бросок, карта…). Один и тот же kind
// на разных сторонах допустим: игрок и Мастер могут бросать кубики.
//
// Клиент рисует ДЕСКРИПТОРЫ, не конкретику: никаких «d20»/«casebook» в именах полей
// (guard агностичности, src/components/turnview/__tests__/agnostic.test.ts).

/** Сторона разговора. Определяет выравнивание и форму хвоста пузыря. */
export type FeedSide = 'gm' | 'player' | 'npc' | 'system';

/** Содержание элемента ленты. */
export type FeedKind =
    | 'scene_divider'
    | 'narration'
    | 'npc_line'
    | 'player_text'
    | 'player_roll'
    | 'inline_map'
    | 'reveal'
    | 'typing';

/** Полный набор ключей рендерера: {side, kind}. */
export interface FeedKey {
    side: FeedSide;
    kind: FeedKind;
}

/** Реплика NPC: имя говорящего над текстом. */
export interface FeedSpeaker {
    id?: string;
    name: string;
    /** Референс портрета — id ассета (заглушка до асс-стора). */
    avatar_ref?: string;
}

/** Исход броска: расклад по слагаемым, цель, запас, ступень исхода. */
export interface FeedRoll {
    /** Слагаемые словами игрока: «внимание +2». */
    terms?: { label: string; value: number }[];
    /** Порог, против которого бросали. */
    target?: number;
    /** Запас до порога (может быть отрицательным). */
    margin?: number;
    /** Машинная ступень исхода («fail»|«partial»|«success»|«crit») — по ней красим тон. */
    tier?: string;
    /** Слово исхода для игрока («успех»). */
    label?: string;
}

/** Раскрытие: портрет или предмет, который появляется впервые. */
export interface FeedReveal {
    /** Имя NPC или предмета. */
    title?: string;
    /** Короткое пояснение под заголовком. */
    subtitle?: string;
    /** Референс портрета/иконки — id ассета. */
    art_ref?: string;
    /** Тип раскрытия: влияет на подпись карточки. */
    kind?: 'npc' | 'item';
}

/** Полезная нагрузка элемента ленты. Форма подстраивается под kind. */
export interface FeedPayload {
    /** Основной текст (проза, реплика, подпись). */
    text?: string;
    speaker?: FeedSpeaker;
    roll?: FeedRoll;
    reveal?: FeedReveal;
    /** Референс карты — id ассета для мини-превью. */
    art_ref?: string;
    /** Проза ещё доезжает — рисуем курсор. */
    streaming?: boolean;
}

/** Элемент ленты: ключ рендера + данные. */
export interface FeedItem extends FeedKey {
    /** Необязательный стабильный id — для ключей React и для дедупликации. */
    id?: string;
    payload: FeedPayload;
}

/** Собирает ключ рендера в строку — для реестра и логов. */
export const feedKeyOf = (side: FeedSide, kind: FeedKind): string => `${side}:${kind}`;

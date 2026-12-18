// Элементы ленты чата: типы, реестр рендереров {side, kind}, примитив пузыря.
// Единственная точка расширения для Мастера — сервер кладёт в ленту дескрипторы,
// клиент подбирает рендерер по ключу {side, kind}.
export { blockToFeedItem, blocksToFeedItems, turnViewToFeedItems } from './adapter';
export { Bubble, bubbleRadii, bubbleAlign, BODY_RADIUS, TAIL_RADIUS } from './Bubble';
export type { BubbleProps } from './Bubble';
export { Feed } from './Feed';
export type { FeedProps } from './Feed';
export {
    FeedItemView,
    registerRenderer,
    rendererFor,
    registeredKeys,
    REQUIRED_KEYS,
} from './registry';
export type { FeedRenderer, FeedRendererProps } from './registry';
export { NarrationBubble, NpcLineBubble, PlayerTextBubble } from './bubbles';
export {
    InlineMapBubble,
    PlayerRollBubble,
    RevealBubble,
    SceneDivider,
    TypingBubble,
} from './specials';
export { feedKeyOf } from './types';
export type {
    FeedItem,
    FeedKey,
    FeedKind,
    FeedPayload,
    FeedReveal,
    FeedRoll,
    FeedSide,
    FeedSpeaker,
} from './types';

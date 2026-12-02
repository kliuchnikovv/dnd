import { WebSocketLike } from './netSource';
import { Kind, Op, Channel } from './frame';

// MasterMessage — одно сообщение в беседе с Мастером.
export interface MasterMessage {
    role: 'user' | 'master';
    text: string;
    streaming?: boolean;
}

export interface MasterChatDeps {
    chatId: string;
    wsUrl: string;
    getToken(): Promise<string>;
    onAuthLost(): void;
    makeSocket?: (url: string) => WebSocketLike;
}

// MasterChatSource — WS-источник прямой беседы с Мастером (channel=master).
// Упрощённая версия NetSource: нет TurnView, только лента MasterMessage.
export class MasterChatSource {
    private committed: MasterMessage[] = [];
    private live: string | null = null;
    private listeners = new Set<(msgs: MasterMessage[]) => void>();
    private ws: WebSocketLike | null = null;
    private outId = 0;
    private closed = false;
    private backoff = 1000;
    private schedule: (fn: () => void, ms: number) => void = setTimeout;

    constructor(private deps: MasterChatDeps) {}

    current(): MasterMessage[] {
        return this.build();
    }

    subscribe(listener: (msgs: MasterMessage[]) => void): () => void {
        this.listeners.add(listener);
        return () => this.listeners.delete(listener);
    }

    async connect(): Promise<void> {
        if (this.closed) return;
        let token: string;
        try {
            token = await this.deps.getToken();
        } catch {
            this.deps.onAuthLost();
            this.closed = true;
            return;
        }
        if (this.closed) return;
        const url = `${this.deps.wsUrl}?token=${encodeURIComponent(token)}&chat_id=${encodeURIComponent(this.deps.chatId)}&channel=${Channel.master}`;
        const make = this.deps.makeSocket ?? ((u: string) => new WebSocket(u) as unknown as WebSocketLike);
        const ws = make(url);
        this.ws = ws;
        let handled = false;
        const handleDisconnect = () => {
            if (handled) return;
            handled = true;
            if (this.ws === ws) this.ws = null;
            if (this.closed) return;
            const wait = this.backoff;
            this.backoff = Math.min(this.backoff * 2, 30_000);
            this.schedule(() => {
                if (!this.closed) this.connect().catch(() => {});
            }, wait);
        };
        ws.onmessage = (e) => this.onFrame(JSON.parse(e.data));
        ws.onopen = () => { this.backoff = 1000; };
        ws.onclose = handleDisconnect;
        ws.onerror = handleDisconnect;
    }

    close(): void {
        this.closed = true;
        const ws = this.ws;
        this.ws = null;
        if (ws) {
            ws.onclose = null;
            ws.onmessage = null;
            ws.onopen = null;
            ws.onerror = null;
            ws.close();
        }
    }

    send(text: string): void {
        if (!this.ws || text.trim() === '') return;
        this.committed = [...this.committed, { role: 'user', text }];
        this.emit();
        this.outId++;
        this.ws.send(JSON.stringify({
            id: this.outId,
            chat_id: this.deps.chatId,
            channel: Channel.master,
            kind: Kind.data,
            op: Op.message,
            payload: { text },
        }));
    }

    private onFrame(f: { kind: string; op: string; payload?: any; error?: any }): void {
        if (f.kind === Kind.error) {
            const msg: string = f.error?.message ?? 'мастер недоступен';
            this.live = null;
            this.committed = [...this.committed, { role: 'master', text: msg }];
            this.emit();
            return;
        }
        switch (f.op) {
            case Op.start:
                this.live = '';
                this.emit();
                break;
            case Op.message:
                if (f.payload?.type === 'text') {
                    this.live = (this.live ?? '') + (f.payload.delta ?? '');
                    this.emit();
                }
                break;
            case Op.done:
                if (this.live !== null) {
                    this.committed = [...this.committed, { role: 'master', text: this.live }];
                    this.live = null;
                    this.emit();
                }
                break;
            case Op.ping:
                this.ws?.send(JSON.stringify({
                    id: 0, chat_id: this.deps.chatId,
                    channel: Channel.master, kind: Kind.signal, op: Op.ping,
                }));
                break;
        }
    }

    private build(): MasterMessage[] {
        if (this.live !== null) {
            return [...this.committed, { role: 'master', text: this.live, streaming: true }];
        }
        return this.committed;
    }

    private emit(): void {
        const msgs = this.build();
        this.listeners.forEach((l) => l(msgs));
    }
}

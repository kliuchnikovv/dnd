import { MasterChatSource, MasterMessage } from '../masterChatSource';
import { WebSocketLike } from '../netSource';

class FakeSocket implements WebSocketLike {
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: string }) => void) | null = null;
  onclose: (() => void) | null = null;
  onerror: (() => void) | null = null;
  sent: string[] = [];
  send(d: string) {
    this.sent.push(d);
  }
  close() {
    this.onclose?.();
  }
  push(frame: unknown) {
    this.onmessage?.({ data: JSON.stringify(frame) });
  }
  open() {
    this.onopen?.();
  }
}

function makeMaster() {
  const fake = new FakeSocket();
  let capturedUrl = '';
  const src = new MasterChatSource({
    chatId: 'c1',
    wsUrl: 'ws://x/chat/ws',
    getToken: async () => 'tok',
    onAuthLost: () => {},
    makeSocket: (url) => {
      capturedUrl = url;
      return fake;
    },
  });
  return { src, fake, getUrl: () => capturedUrl };
}

// Канал master отличается от игрового chat — в URL он должен стоять явно,
// иначе сервер откроет игровую сессию вместо прямой беседы.
test('подключается к каналу master с токеном и chat_id', async () => {
  const { src, getUrl } = makeMaster();
  await src.connect();
  const url = getUrl();
  expect(url).toContain('channel=master');
  expect(url).toContain('token=tok');
  expect(url).toContain('chat_id=c1');
});

test('сообщение игрока уходит в сокет и попадает в ленту справа', async () => {
  const { src, fake } = makeMaster();
  await src.connect();
  src.send('где выход?');
  expect(fake.sent.length).toBe(1);
  const sent = JSON.parse(fake.sent[0]);
  expect(sent.op).toBe('message');
  expect(sent.channel).toBe('master');
  expect(sent.payload.text).toBe('где выход?');
  const msgs = src.current();
  expect(msgs.length).toBe(1);
  expect(msgs[0].role).toBe('user');
  expect(msgs[0].text).toBe('где выход?');
});

test('поток ответа Мастера собирается в одно сообщение по done', async () => {
  const { src, fake } = makeMaster();
  await src.connect();
  src.send('что видно?');

  fake.push({ kind: 'meta', op: 'start', payload: { role: 'gm' } });
  fake.push({ kind: 'data', op: 'message', payload: { type: 'text', delta: 'На пристани ' } });
  fake.push({ kind: 'data', op: 'message', payload: { type: 'text', delta: 'пусто.' } });

  // Во время стрима в ленте живой блок, а не два отдельных сообщения.
  let msgs = src.current();
  expect(msgs.length).toBe(2);
  expect(msgs[1].role).toBe('master');
  expect(msgs[1].streaming).toBe(true);
  expect(msgs[1].text).toBe('На пристани пусто.');

  fake.push({ kind: 'meta', op: 'done' });
  msgs = src.current();
  expect(msgs.length).toBe(2);
  expect(msgs[1].streaming).toBeUndefined();
  expect(msgs[1].text).toBe('На пристани пусто.');
});

test('error-кадр показывается игроку и не ломает ленту', async () => {
  const { src, fake } = makeMaster();
  await src.connect();
  src.send('вопрос?');
  fake.push({
    kind: 'error',
    op: 'message',
    error: { message: 'llm: daily user budget exceeded' },
  });
  const msgs = src.current();
  expect(msgs.length).toBe(2);
  expect(msgs[1].role).toBe('master');
  expect(msgs[1].text).toContain('budget');
});

test('ping от сервера отвечается тем же каналом', async () => {
  const { src, fake } = makeMaster();
  await src.connect();
  fake.push({ kind: 'signal', op: 'ping' });
  expect(fake.sent.length).toBe(1);
  const pong = JSON.parse(fake.sent[0]);
  expect(pong.op).toBe('ping');
  expect(pong.channel).toBe('master');
});

test('подписчик получает обновления ленты', async () => {
  const { src, fake } = makeMaster();
  const seen: MasterMessage[][] = [];
  src.subscribe((m) => seen.push(m));
  await src.connect();
  src.send('вопрос?');
  expect(seen.length).toBeGreaterThan(0);
  expect(seen[seen.length - 1][0].role).toBe('user');
  fake.push({ kind: 'meta', op: 'start', payload: { role: 'gm' } });
  fake.push({ kind: 'data', op: 'message', payload: { type: 'text', delta: 'ответ' } });
  fake.push({ kind: 'meta', op: 'done' });
  expect(seen.length).toBeGreaterThan(1);
  expect(seen[seen.length - 1][1].text).toBe('ответ');
});

// Сервер шлёт start перед дельтами, но если кадр потерялся (реконнект),
// дельты приходят без него — ответ всё равно должен попасть в ленту.
test('дельты без start всё равно собираются в ответ', async () => {
  const { src, fake } = makeMaster();
  await src.connect();
  src.send('вопрос?');
  fake.push({ kind: 'data', op: 'message', payload: { type: 'text', delta: 'ответ' } });
  fake.push({ kind: 'meta', op: 'done' });
  const msgs = src.current();
  expect(msgs.length).toBe(2);
  expect(msgs[1].role).toBe('master');
  expect(msgs[1].text).toBe('ответ');
});

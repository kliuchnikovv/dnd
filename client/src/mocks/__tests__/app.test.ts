import { readFileSync } from 'fs';
import { join } from 'path';

// The archetype catalogue lives with the ruleset on the server
// (GET /rulesets/{kind}/archetypes). It used to be kept here as a mock
// fixture, and a copy of a catalogue is a catalogue that drifts: the list of
// archetypes and the sheet that comes out of them are one and the same
// knowledge, and the two must not disagree.
//
// The guard below is the point of the move: the client must not grow a
// second copy back.

describe('the mock fixtures', () => {
  it('не содержат каталога архетипов — он живёт с правилом на сервере', () => {
    const src = readFileSync(join(__dirname, '..', 'app.ts'), 'utf8');
    expect(src).not.toMatch(/export const (thresholdCreation|dnd5eCreation|vignetteCreation)/);
    expect(src).not.toMatch(/export const rulesets\b/);
  });

  it('не содержат листа персонажа — его собирает правило', () => {
    const src = readFileSync(join(__dirname, '..', 'app.ts'), 'utf8');
    // Лист — язык правила (характеристики fivee, четыре атрибута «Порога»).
    // Клиент его не читает и не пишет.
    expect(src).not.toMatch(/max_hp|"attrs"|"str":\s*\d/);
  });
});

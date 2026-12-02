-- 0005: имя и архетип персонажа, нужные для GET /characters.
-- user_id уже есть (0004), но не заполнялся при сохранении — здесь не меняем.
ALTER TABLE characters
    ADD COLUMN IF NOT EXISTS name      TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS archetype TEXT NOT NULL DEFAULT '';

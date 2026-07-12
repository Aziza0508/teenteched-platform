-- TeenTechEd: дедупликация личных диалогов на уровне БД.
-- direct_key — отсортированная пара участников ("uuid:uuid"); уникальный
-- частичный индекс закрывает гонку check-then-insert в CreateConversation.
ALTER TABLE conversations ADD COLUMN direct_key TEXT;

-- Бэкфилл ключа для существующих direct-диалогов.
UPDATE conversations c
SET direct_key = m.key
FROM (
    SELECT conversation_id, string_agg(user_id::text, ':' ORDER BY user_id) AS key
    FROM conversation_members
    GROUP BY conversation_id
) m
WHERE c.type = 'direct' AND m.conversation_id = c.id;

-- У дублей с одинаковым составом ключ остаётся только у самого раннего диалога.
UPDATE conversations c
SET direct_key = NULL
FROM (
    SELECT id, row_number() OVER (PARTITION BY direct_key ORDER BY created_at, id) AS rn
    FROM conversations
    WHERE direct_key IS NOT NULL
) d
WHERE c.id = d.id AND d.rn > 1;

CREATE UNIQUE INDEX idx_conversations_direct_key
    ON conversations(direct_key) WHERE direct_key IS NOT NULL;

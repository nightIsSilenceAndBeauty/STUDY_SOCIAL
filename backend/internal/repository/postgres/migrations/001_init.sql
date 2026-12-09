CREATE EXTENSION IF NOT EXISTS pgcrypto WITH SCHEMA public;

CREATE TABLE users (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nickname            TEXT NOT NULL,
    nickname_normalized TEXT NOT NULL,
    password_hash       TEXT NOT NULL,
    display_name        TEXT NOT NULL DEFAULT '',
    about               TEXT NOT NULL DEFAULT '',
    profile_visibility  TEXT NOT NULL DEFAULT 'private',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT users_nickname_normalized_unique
        UNIQUE (nickname_normalized),
    CONSTRAINT users_nickname_normalized_length_check
        CHECK (length(nickname_normalized) BETWEEN 3 AND 32),
    CONSTRAINT users_profile_visibility_check
        CHECK (profile_visibility IN ('public', 'shared_groups', 'private'))
);

CREATE TABLE sessions (
    id         TEXT PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,

    CONSTRAINT sessions_expiry_after_creation_check
        CHECK (expires_at > created_at)
);

CREATE INDEX sessions_expiry_idx
    ON sessions (expires_at);

CREATE TABLE chats (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kind            TEXT NOT NULL,
    title           TEXT NOT NULL DEFAULT '',
    owner_id        UUID REFERENCES users (id) ON DELETE CASCADE,
    direct_user_low UUID REFERENCES users (id) ON DELETE CASCADE,
    direct_user_high UUID REFERENCES users (id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chats_kind_check
        CHECK (kind IN ('direct', 'group')),
    CONSTRAINT chats_kind_membership_shape_check
        CHECK (
            (
                kind = 'group'
                AND owner_id IS NOT NULL
                AND direct_user_low IS NULL
                AND direct_user_high IS NULL
            )
            OR
            (
                kind = 'direct'
                AND owner_id IS NULL
                AND direct_user_low IS NOT NULL
                AND direct_user_high IS NOT NULL
                AND direct_user_low < direct_user_high
            )
        )
);

CREATE UNIQUE INDEX chats_direct_pair_unique_idx
    ON chats (direct_user_low, direct_user_high)
    WHERE kind = 'direct';

CREATE TABLE chat_members (
    chat_id   UUID NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    user_id   UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role      TEXT NOT NULL DEFAULT 'member',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    left_at   TIMESTAMPTZ,

    CONSTRAINT chat_members_primary_key
        PRIMARY KEY (chat_id, user_id),
    CONSTRAINT chat_members_role_check
        CHECK (role IN ('owner', 'member'))
);

CREATE INDEX chat_members_user_active_idx
    ON chat_members (user_id, chat_id)
    WHERE left_at IS NULL;

CREATE TABLE messages (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id           UUID NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    sender_id         UUID NOT NULL REFERENCES users (id),
    client_request_id UUID NOT NULL,
    body              TEXT NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT messages_request_idempotency_unique
        UNIQUE (sender_id, client_request_id),
    CONSTRAINT messages_body_length_check
        CHECK (length(btrim(body)) BETWEEN 1 AND 10000)
);

CREATE INDEX messages_chat_page_idx
    ON messages (chat_id, created_at DESC, id DESC);

-- public.revoked_tokens definition

-- Drop table

-- DROP TABLE public.revoked_tokens;

CREATE TABLE public.revoked_tokens (
	id uuid DEFAULT uuid_generate_v4() NOT NULL,
	token_hash varchar(64) NOT NULL,
	user_id uuid NULL,
	expires_at timestamptz NOT NULL,
	created_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
	CONSTRAINT revoked_tokens_token_hash_key UNIQUE (token_hash),
	CONSTRAINT revoked_tokens_pkey PRIMARY KEY (id)
);
CREATE INDEX idx_revoked_tokens_token_hash ON public.revoked_tokens USING btree (token_hash);
CREATE INDEX idx_revoked_tokens_expires_at ON public.revoked_tokens USING btree (expires_at);

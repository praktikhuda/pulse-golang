-- ====================================================================
-- MIGRASI TABEL UPLOAD SESSIONS (CHUNKED & RESUMABLE MULTIPART UPLOAD)
-- ====================================================================

CREATE TABLE IF NOT EXISTS public.upload_sessions (
    id uuid DEFAULT uuid_generate_v4() NOT NULL,
    minio_upload_id text NOT NULL,
    app_id uuid NULL,
    user_id uuid NULL,
    app_domain varchar(255) NOT NULL,
    filename varchar(255) NOT NULL,
    storage_name varchar(255) NOT NULL,
    target_path text NOT NULL,
    extension varchar(20) NOT NULL,
    mime_type varchar(100) NOT NULL,
    file_type varchar(20) NOT NULL DEFAULT 'document',
    total_size bigint NOT NULL,
    chunk_size bigint NOT NULL DEFAULT 5242880,
    total_chunks int NOT NULL,
    uploaded_parts jsonb NOT NULL DEFAULT '[]'::jsonb,
    status varchar(20) NOT NULL DEFAULT 'uploading', -- 'uploading', 'completed', 'aborted', 'expired'
    expires_at timestamptz NOT NULL,
    created_at timestamptz DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT upload_sessions_pkey PRIMARY KEY (id),
    CONSTRAINT fk_sessions_app FOREIGN KEY (app_id) REFERENCES public.allowed_apps(id) ON DELETE SET NULL,
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON public.upload_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON public.upload_sessions(status);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON public.upload_sessions(expires_at);

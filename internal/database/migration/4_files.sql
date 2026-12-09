-- ====================================================================
-- MIGRASI TABEL FILES (HYBRID OBJECT STORAGE MINIO)
-- ====================================================================

-- 1. TABEL FILES (METADATA FILE UNTUK DOKUMEN, VIDEO, & 3-TIER WEBP)
CREATE TABLE IF NOT EXISTS public.files (
    id uuid DEFAULT uuid_generate_v4() NOT NULL,
    app_id uuid NULL,                               -- FK allowed_apps (nullable untuk admin)
    user_id uuid NULL,                              -- FK users (nullable)
    upload_job_id varchar(64) NULL,                 -- ID tracking SSE latar belakang
    original_name varchar(255) NOT NULL,
    storage_name varchar(255) NOT NULL,            -- Base name di storage: "<uuid>-nama"
    bucket_name varchar(63) NOT NULL,               -- Nama bucket pusat (misal: "drive")
    app_domain varchar(255) NOT NULL,               -- Domain aplikasi (misal: "dashboard.bpsdm.go.id" atau "default")
    extension varchar(20) NOT NULL,                 -- "png", "jpg", "mp4", "pdf", dll
    mime_type varchar(100) NOT NULL,
    file_type varchar(20) NOT NULL DEFAULT 'image', -- 'image', 'video', 'document', 'audio'
    
    -- Metadata Ukuran (Byte)
    ori_size bigint NOT NULL,
    preview_size bigint NULL,                       -- NULL jika bukan gambar (WebP 500x500)
    thumbnail_size bigint NULL,                     -- NULL jika bukan gambar (WebP 100x100)
    
    status varchar(20) NOT NULL DEFAULT 'completed',-- 'processing', 'completed', 'failed'
    created_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
    updated_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
    deleted_at timestamptz DEFAULT NULL,            -- Soft Delete
    CONSTRAINT files_pkey PRIMARY KEY (id),
    CONSTRAINT fk_files_app FOREIGN KEY (app_id) REFERENCES public.allowed_apps(id) ON DELETE SET NULL,
    CONSTRAINT fk_files_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_files_app_id ON public.files USING btree (app_id);
CREATE INDEX IF NOT EXISTS idx_files_user_id ON public.files USING btree (user_id);
CREATE INDEX IF NOT EXISTS idx_files_upload_job_id ON public.files USING btree (upload_job_id);
CREATE INDEX IF NOT EXISTS idx_files_file_type ON public.files USING btree (file_type);
CREATE INDEX IF NOT EXISTS idx_files_deleted_at ON public.files USING btree (deleted_at);
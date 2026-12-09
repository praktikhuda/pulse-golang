-- public.allowed_apps definition

-- Drop table

-- DROP TABLE public.allowed_apps;

CREATE TABLE public.allowed_apps (
	id uuid DEFAULT uuid_generate_v4() NOT NULL,
	"name" varchar(255) NOT NULL,
	"domain" varchar(255) NOT NULL,
	created_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
	updated_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
	deleted_at timestamptz DEFAULT NULL,
	CONSTRAINT allowed_apps_domain_key UNIQUE (domain),
	CONSTRAINT allowed_apps_pkey PRIMARY KEY (id)
);
CREATE INDEX idx_allowed_apps_domain ON public.allowed_apps USING btree (domain);
CREATE INDEX idx_allowed_apps_deleted_at ON public.allowed_apps USING btree (deleted_at);
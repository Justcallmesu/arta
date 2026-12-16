-- +goose Up
CREATE TYPE owner_type AS ENUM ('user', 'system');

CREATE TABLE public.accounts (
    id uuid NOT NULL PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone,
    owner_type owner_type NOT NULL,
    name text NOT NULL,
    balance bigint DEFAULT 0 NOT NULL,
    user_id uuid NULL UNIQUE REFERENCES public.users(id) ON DELETE RESTRICT,
    CONSTRAINT account_owner_check CHECK((owner_type = 'user' AND user_id IS NOT NULL) OR (owner_type = 'system' AND user_id IS NULL)
    )
);

CREATE UNIQUE INDEX idx_accounts_system_name ON public.accounts(name) WHERE owner_type = 'system';

CREATE TABLE public.transactions (
    id uuid NOT NULL PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    amount bigint NOT NULL CHECK (amount > 0),
    transfer_id uuid NOT NULL,
    source_account_id uuid NOT NULL REFERENCES public.accounts(id) ON DELETE RESTRICT,
    destination_account_id uuid NOT NULL REFERENCES public.accounts(id) ON DELETE RESTRICT,
    CONSTRAINT transaction_different_accounts CHECK(
     (source_account_id <> destination_account_id)
    ) 
);

CREATE INDEX idx_transactions_transfer_id ON public.transactions(transfer_id);
CREATE INDEX idx_transactions_destination ON public.transactions(destination_account_id, created_at);
CREATE INDEX idx_transactions_source ON public.transactions(source_account_id, created_at);

-- +goose Down
DROP TABLE public.transactions;
DROP TABLE public.accounts;

DROP TYPE owner_type;
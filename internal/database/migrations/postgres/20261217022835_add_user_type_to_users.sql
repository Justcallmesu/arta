-- +goose Up
CREATE TYPE user_type AS ENUM ('staff', 'customer');

ALTER TABLE public.users ADD COLUMN user_type user_type;
UPDATE public.users SET user_type = CASE WHEN role_id IS NOT NULL THEN 'staff'::user_type ELSE 'customer'::user_type END;
ALTER TABLE public.users ALTER COLUMN user_type SET NOT NULL;

ALTER TABLE public.users ADD CONSTRAINT user_type_role_check CHECK ((user_type = 'staff' AND role_id IS NOT NULL ) OR (user_type = 'customer' AND role_id IS NULL));

-- +goose Down

ALTER TABLE public.users DROP CONSTRAINT user_type_role_check;
ALTER TABLE public.users DROP COLUMN user_type;

DROP TYPE user_type;

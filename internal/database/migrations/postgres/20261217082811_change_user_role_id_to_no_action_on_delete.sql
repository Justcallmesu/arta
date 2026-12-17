-- +goose Up
ALTER TABLE public.users DROP CONSTRAINT users_role_id_fkey;
ALTER TABLE public.users ADD CONSTRAINT users_role_id_fkey FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE NO ACTION;

-- +goose Down
ALTER TABLE public.users DROP CONSTRAINT users_role_id_fkey;
ALTER TABLE public.users ADD CONSTRAINT users_role_id_fkey FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE SET NULL;

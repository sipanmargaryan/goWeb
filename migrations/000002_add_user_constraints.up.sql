ALTER TABLE users
ADD CONSTRAINT users_name_not_empty
CHECK (length(name) > 0);

ALTER TABLE users
ADD CONSTRAINT users_password_not_empty
CHECK (length(password) > 0);
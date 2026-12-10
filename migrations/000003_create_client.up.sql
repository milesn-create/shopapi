CREATE TABLE client(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_name TEXT NOT NULL,
    client_surname TEXT NOT NULL,
    birthday DATE NOT NULL,
    gender TEXT NOT NULL CHECK (gender IN ('male', 'female')),
    registration_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    address_id UUID NOT NULL REFERENCES address(id)
);
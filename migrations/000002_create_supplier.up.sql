CREATE TABLE supplier(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    address_id UUID REFERENCES address(id) NOT NULL,
    phone_number TEXT NOT NULL
);
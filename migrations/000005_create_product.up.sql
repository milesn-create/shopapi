CREATE TABLE product(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    price NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    available_stock INT NOT NULL CHECK (available_stock >= 0),
    last_update_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    supplier_id UUID NOT NULL REFERENCES supplier(id),
    image_id UUID REFERENCES images(id)
);
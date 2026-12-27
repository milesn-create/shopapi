ALTER TABLE product DROP CONSTRAINT product_image_id_fkey;
ALTER TABLE product
ADD CONSTRAINT product_image_id_fkey FOREIGN KEY (image_id) REFERENCES images(id) ON DELETE
SET NULL;
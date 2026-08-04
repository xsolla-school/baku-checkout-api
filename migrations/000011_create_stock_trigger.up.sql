CREATE
OR REPLACE FUNCTION set_updated_at_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    -- Переменная NEW содержит новую версию строки, которую пытаются сохранить.
    -- Мы принудительно меняем в ней поле времени на текущее (NOW).
    NEW.updated_at
= NOW();

    -- Возвращаем обновленную строку для сохранения в таблицу
RETURN NEW;
END;
$$
LANGUAGE plpgsql;


CREATE TRIGGER update_items_timestamp
    BEFORE UPDATE ON items
    FOR EACH ROW
    EXECUTE PROCEDURE set_updated_at_timestamp();
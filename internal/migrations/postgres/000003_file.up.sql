CREATE TABLE files (
                          id serial not null primary key,
                          original_file_name varchar not null,
                          file_name varchar not null,
                          data JSON null,
                          model_name varchar not null,
                          model_id integer not null,
                          created_at timestamp default CURRENT_TIMESTAMP not null,
                          updated_at timestamp default CURRENT_TIMESTAMP not null
);


CREATE TRIGGER update_files_trigger
    BEFORE UPDATE
    ON
        files
    FOR EACH ROW
    EXECUTE PROCEDURE update_dates();
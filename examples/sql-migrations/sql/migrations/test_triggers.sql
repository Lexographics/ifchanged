

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS todo_count integer NOT NULL DEFAULT 0;

DROP TRIGGER IF EXISTS todos_sync_user_todo_count ON todos;
CREATE TRIGGER todos_sync_user_todo_count
AFTER INSERT OR UPDATE OR DELETE ON todos
FOR EACH ROW
EXECUTE FUNCTION sync_user_todo_count();


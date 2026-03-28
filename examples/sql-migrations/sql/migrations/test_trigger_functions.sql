

CREATE OR REPLACE FUNCTION recount_user_todos(p_user_id uuid)
RETURNS void
LANGUAGE plpgsql
AS $$
BEGIN
  IF p_user_id IS NULL THEN
    RETURN;
  END IF;

  UPDATE users
  SET todo_count = (
    SELECT COUNT(*)
    FROM todos
    WHERE todos.user_id = p_user_id
  )
  WHERE users.id = p_user_id;
END;
$$;


CREATE OR REPLACE FUNCTION sync_user_todo_count()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    PERFORM recount_user_todos(NEW.user_id);
    RETURN NEW;
  ELSIF TG_OP = 'DELETE' THEN
    PERFORM recount_user_todos(OLD.user_id);
    RETURN OLD;
  ELSIF TG_OP = 'UPDATE' THEN
    IF NEW.user_id IS DISTINCT FROM OLD.user_id THEN
      PERFORM recount_user_todos(OLD.user_id);
    END IF;
    PERFORM recount_user_todos(NEW.user_id);
    RETURN NEW;
  END IF;

  RETURN NULL;
END;
$$;


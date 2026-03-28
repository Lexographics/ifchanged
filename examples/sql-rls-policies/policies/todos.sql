ALTER TABLE todos FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS "Users can access their own row" ON todos;
CREATE POLICY "Users can SELECT their own todos"
  ON todos
  FOR SELECT
  USING (user_id = current_setting('jwt.claims.user_id', true)::uuid);


DROP POLICY IF EXISTS "Users can INSERT their own todos" ON todos;
CREATE POLICY "Users can INSERT their own todos"
  ON todos
  FOR INSERT
  WITH CHECK (user_id = current_setting('jwt.claims.user_id', true)::uuid);


DROP POLICY IF EXISTS "Users can UPDATE their own todos" ON todos;
CREATE POLICY "Users can UPDATE their own todos"
  ON todos
  FOR UPDATE
  USING (user_id = current_setting('jwt.claims.user_id', true)::uuid)
  WITH CHECK (user_id = current_setting('jwt.claims.user_id', true)::uuid);


DROP POLICY IF EXISTS "Users can DELETE their own todos" ON todos;
CREATE POLICY "Users can DELETE their own todos"
  ON todos
  FOR DELETE
  USING (user_id = current_setting('jwt.claims.user_id', true)::uuid);


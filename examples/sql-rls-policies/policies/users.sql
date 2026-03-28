ALTER TABLE users FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS "Users can access their own row" ON users;
CREATE POLICY "Users can access their own row"
  ON users
  FOR SELECT
  USING (id = current_setting('jwt.claims.user_id')::uuid);

DROP POLICY IF EXISTS "Users can update their own row" ON users;
CREATE POLICY "Users can update their own row"
  ON users
  FOR UPDATE
  USING (id = current_setting('jwt.claims.user_id')::uuid);

CREATE TABLE IF NOT EXISTS user_votes (
                                        user_id INT NOT NULL,
                                        vote INT CHECK (vote IN (-1, 1)),
                                        voter_id INT NOT NULL,
                                        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                        deleted_at TIMESTAMPTZ,
                                        PRIMARY KEY (voter_id, user_id)
);

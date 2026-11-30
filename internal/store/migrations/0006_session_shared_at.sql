-- shared_at: when the session was last shared on its project. A topic created after it is news to the session
-- (the TOPIC_ADDED notice); one created before was already there when the session started on the project.
ALTER TABLE sessions ADD COLUMN shared_at TEXT;
-- A session shared before this was kept: its last-seen time, which is at or after its real share (a topic made
-- before it was in the project then), so it still hears of topics added from now on.
UPDATE sessions SET shared_at = updated_at WHERE project IS NOT NULL;

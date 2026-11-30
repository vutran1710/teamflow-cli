-- shared_at: when the session was last shared on its project. A topic created after it is news to the session
-- (the TOPIC_ADDED notice); one created before was already there when the session started on the project.
ALTER TABLE sessions ADD COLUMN shared_at TEXT;

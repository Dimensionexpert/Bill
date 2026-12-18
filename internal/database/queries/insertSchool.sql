INSERT INTO schools (
	cluster_code,
	school_code
)
VALUES (?,?)
ON CONFLICT DO NOTHING;

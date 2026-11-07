INSERT INTO school_reports (
    scope, section, year, month, school_code,amount
)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(scope, section, year, month, school_code)
DO UPDATE SET
    amount = excluded.amount;

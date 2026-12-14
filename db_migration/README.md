# Database migrations

Alembic manages the PostgreSQL schema for the Go application. The SQLAlchemy
models in `models.py` describe the same tables used by the Go repository.

From the `rider-backend` directory, install the migration dependencies and set
`DATABASE_URL` (or `POSTGRES_DSN`) in `.env` to a PostgreSQL connection string.
Then run:

```powershell
python -m pip install -r db_migration/requirements.txt
python -m alembic -c db_migration/alembic.ini upgrade head
```

The first migration creates `users` and `rider_id_counters`. RiderIDs use the
first initial of the first and last name, ignoring middle names, followed by a
four-digit counter per initials pair (for example, `SP0001`). The Go repository
increments that counter and inserts the user in one transaction. Each pair has
a maximum of 9,999 IDs.

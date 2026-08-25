package credential

type PostgresRepository struct{ DSN string }

func NewPostgresRepository(dsn string) *PostgresRepository { return &PostgresRepository{DSN: dsn} }

package config

type Config struct {
	DBURL string
	RedisURL string
} 

func Load() Config {
	return Config {
		DBURL: "postgres://jobq:jobq@localhost:5432/jobq",
		RedisURL: "localhost:6379",
	}
}
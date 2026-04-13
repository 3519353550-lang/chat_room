package configs

type Configs struct {
	Mysql struct {
		Host     string
		Port     int
		User     string
		Password string
		Database string
	}
	Redis struct {
		Host     string
		Port     int
		Password string
		Database int
	}

	SendSms struct {
		Account  string
		Password string
	}
}

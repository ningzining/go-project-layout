package db

const (
	MysqlDriver    = "mysql"
	PostgresDriver = "postgres"
)

type Options struct {
	Driver          string        // 数据库驱动，mysql、postgres
	Dsn             string        // 数据库连接字符串
	MaxIdleConns    int           // 最大空闲连接数
	MaxOpenConns    int           // 最大打开连接数
	ConnMaxLifetime int           // 连接最大生命周期，单位秒s
	ConnMaxIdleTime int           // 连接最大空闲时间，单位秒s
	Logger          LoggerOptions // 日志配置
}

type LoggerOptions struct {
	Level      string // 日志级别，默认info
	Dir        string // 日志文件路径，默认为空表示控制台输出
	FileName   string // 日志文件名，默认db.log
	MaxSize    int    // 日志文件最大大小（MB），默认10MB
	MaxAge     int    // 日志文件最大保存天数，默认30天
	MaxBackups int    // 日志文件最大保存个数，默认30个
	Compress   bool   // 是否压缩日志文件，默认不压缩
}

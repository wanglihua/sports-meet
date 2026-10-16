package config

const DbDriverName = "postgres"                                                          // mysql
const DbDialect = "postgres"                                                             // mysql
const DbUrlDefault = "postgres://postgres:postgres@localhost/sport_test?sslmode=disable" // 应用正式和开发运行时，DB_URL一定是取 .env 中定义的。这是mysql时的格式 root:root@/sport?parseTime=True&charset=utf8mb4&loc=Asia%2FShanghai
const DbUrlEnv = "DB_URL"

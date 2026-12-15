package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 生成产物统一做 CRLF，兼容 Windows 侧 diff/工具链
const crlf = "\r\n"

var (
	autoIncrementRe  = regexp.MustCompile(`AUTO_INCREMENT=\d+`)
	autoRandomBaseRe = regexp.MustCompile(` /\*T!\[auto_rand_base\] AUTO_RANDOM_BASE=\d+ \*/`)
	titleCaser       = cases.Title(language.Und)

	// 表名/列名 + word.txt 词条，用于生成 gconst/word.go 时去重
	fields = make(map[string]bool)
)

type dbConf struct {
	Host     string `yaml:"host"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Db       string `yaml:"db"`
}

type config struct {
	Db         dbConf `yaml:"db"`
	Risingwave dbConf `yaml:"risingwave"`
}

func main() {
	if err := generateDb(); err != nil {
		log.Fatalf("generateDb: %v", err)
	}
	if err := generateWords(); err != nil {
		log.Fatalf("generateWords: %v", err)
	}
}

func generateDb() error {
	conf, err := loadConfig("config.yaml")
	if err != nil {
		return err
	}

	uri := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		conf.Db.User, conf.Db.Password, conf.Db.Host, conf.Db.Db)

	g := gen.NewGenerator(gen.Config{
		OutPath:      "db/gameQuery",
		ModelPkgPath: "gdbmodel",
		Mode:         gen.WithDefaultQuery | gen.WithQueryInterface | gen.WithoutContext,
	})

	conn, err := gorm.Open(mysql.Open(uri), &gorm.Config{Logger: quietLogger()})
	if err != nil {
		return fmt.Errorf("连接 MySQL/TiDB: %w", err)
	}

	if err := os.RemoveAll("db"); err != nil {
		return err
	}
	if err := os.RemoveAll("../gdbmodel"); err != nil {
		return err
	}

	g.UseDB(conn)
	g.WithDataTypeMap(map[string]func(gorm.ColumnType) (dataType string){
		"float":   decimalType,
		"double":  decimalType,
		"decimal": decimalType,
	})
	g.WithImportPkgPath("github.com/shopspring/decimal")
	g.ApplyBasic(g.GenerateAllTable()...)
	g.Execute()

	if err := copyGoFiles("db/gdbmodel", "../gdbmodel"); err != nil {
		return fmt.Errorf("复制 gdbmodel: %w", err)
	}
	if err := os.RemoveAll("db"); err != nil {
		return err
	}

	if err := collectDbFields(conn, conf.Db.Db); err != nil {
		return err
	}
	if err := dbBackup(conn, "db.sql"); err != nil {
		return err
	}
	if err := risingwaveBackup(conf.Risingwave, "risingwave.sql"); err != nil {
		return err
	}
	return sanitizeDbSQL("db.sql")
}

func decimalType(gorm.ColumnType) string {
	return "decimal.Decimal"
}

func loadConfig(path string) (*config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var conf config
	if err := yaml.Unmarshal(data, &conf); err != nil {
		return nil, err
	}
	return &conf, nil
}

func quietLogger() logger.Interface {
	// 生成/备份场景不需要逐条 SQL；阈值拉大避免误报慢查询
	return logger.New(
		log.New(os.Stdout, crlf, log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second * 1000,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)
}

func collectDbFields(db *gorm.DB, dbname string) error {
	tables, err := queryStrings(db, "SHOW TABLES")
	if err != nil {
		return err
	}
	for _, table := range tables {
		fields[table] = true
		columns, err := queryStrings(db,
			"SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE table_name = ? AND table_schema = ?",
			table, dbname)
		if err != nil {
			return fmt.Errorf("读取表字段 %s: %w", table, err)
		}
		for _, column := range columns {
			fields[column] = true
		}
	}
	return nil
}

func dbBackup(db *gorm.DB, filename string) error {
	tables, err := queryStrings(db, "SHOW TABLES")
	if err != nil {
		return err
	}

	var b strings.Builder
	for _, table := range tables {
		var v struct {
			CreateTable string `gorm:"column:Create Table"`
		}
		// 表名来自 SHOW TABLES，非用户输入
		if err := db.Raw("SHOW CREATE TABLE " + table).Scan(&v).Error; err != nil {
			return fmt.Errorf("SHOW CREATE TABLE %s: %w", table, err)
		}
		b.WriteString(v.CreateTable)
		b.WriteString(";")
		b.WriteString(crlf)
		b.WriteString(crlf)
		log.Println("tidb backup", table)
	}
	return os.WriteFile(filename, []byte(b.String()), 0666)
}

func risingwaveBackup(conf dbConf, filename string) error {
	host, port, err := splitHostPort(conf.Host)
	if err != nil {
		return fmt.Errorf("risingwave host: %w", err)
	}
	dsn := fmt.Sprintf("host=%s user=%s password='%s' dbname=%s port=%s sslmode=disable",
		host, conf.User, conf.Password, conf.Db, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: quietLogger()})
	if err != nil {
		return fmt.Errorf("连接 RisingWave: %w", err)
	}

	var b strings.Builder

	tables, err := queryStrings(db, "SHOW TABLES")
	if err != nil {
		return err
	}
	for _, table := range tables {
		sql, err := showCreateSQL(db, "SHOW CREATE TABLE "+table)
		if err != nil {
			return fmt.Errorf("SHOW CREATE TABLE %s: %w", table, err)
		}
		appendSQL(&b, sql)
	}

	views, err := queryStrings(db, "SHOW MATERIALIZED VIEWS")
	if err != nil {
		return err
	}
	for _, view := range views {
		sql, err := showCreateSQL(db, "SHOW CREATE MATERIALIZED VIEW "+view)
		if err != nil {
			return fmt.Errorf("SHOW CREATE MATERIALIZED VIEW %s: %w", view, err)
		}
		appendSQL(&b, sql)
		log.Println("risingwave backup", view)
	}

	return os.WriteFile(filename, []byte(b.String()), 0666)
}

func showCreateSQL(db *gorm.DB, query string) (string, error) {
	var v struct {
		CreateSql string `gorm:"column:Create Sql"`
	}
	if err := db.Raw(query).Scan(&v).Error; err != nil {
		return "", err
	}
	return v.CreateSql, nil
}

func appendSQL(b *strings.Builder, sql string) {
	b.WriteString(sql)
	b.WriteString(";")
	b.WriteString(crlf)
	b.WriteString(crlf)
}

func sanitizeDbSQL(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	s := string(data)
	s = autoIncrementRe.ReplaceAllString(s, "")
	s = autoRandomBaseRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, " DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci", "")
	s = strings.ReplaceAll(s, "COLLATE utf8mb4_general_ci ", "")
	return os.WriteFile(filename, []byte(s), 0666)
}

func generateWords() error {
	content, err := os.ReadFile("../gconst/word.txt")
	if err != nil {
		return err
	}

	words := strings.Split(string(content), "\n")
	sort.Slice(words, func(i, j int) bool {
		return len(words[i]) < len(words[j])
	})

	var constText strings.Builder
	for _, v := range words {
		v = strings.ToLower(strings.TrimSpace(v))
		v = strings.Map(func(r rune) rune {
			switch r {
			case ' ', '\t', '\r', '\n':
				return -1
			default:
				return r
			}
		}, v)
		if v == "" || fields[v] {
			continue
		}
		fields[v] = true
		constText.WriteString(v)
		constText.WriteString(crlf)
	}

	sortFields := make([]string, 0, len(fields))
	for k := range fields {
		sortFields = append(sortFields, k)
	}
	sort.Slice(sortFields, func(i, j int) bool {
		return len(sortFields[i]) < len(sortFields[j])
	})

	var out strings.Builder
	out.WriteString("// Code generated by code. DO NOT EDIT.")
	out.WriteString(crlf)
	out.WriteString("package gconst")
	out.WriteString(crlf)
	out.WriteString(crlf)
	out.WriteString("//代码中不能直接使用字符串,必须用此文件定义的变量")
	out.WriteString(crlf)
	out.WriteString(crlf)
	out.WriteString("const (")
	out.WriteString(crlf)
	for _, k := range sortFields {
		name := strings.ReplaceAll(k, "_", " ")
		name = titleCaser.String(name)
		name = strings.ReplaceAll(name, " ", "")
		fmt.Fprintf(&out, "\t%s=\"%s\"%s", name, k, crlf)
	}
	out.WriteString(")")
	out.WriteString(crlf)

	if err := os.WriteFile("../gconst/word.go", []byte(out.String()), 0666); err != nil {
		return err
	}
	return os.WriteFile("../gconst/word.txt", []byte(constText.String()), 0666)
}

func queryStrings(db *gorm.DB, sql string, args ...any) ([]string, error) {
	var rows []string
	if err := db.Raw(sql, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func splitHostPort(hostPort string) (host, port string, err error) {
	host, port, ok := strings.Cut(hostPort, ":")
	if !ok || host == "" || port == "" {
		return "", "", fmt.Errorf("期望 host:port，得到 %q", hostPort)
	}
	return host, port, nil
}

func copyGoFiles(srcDir, dstDir string) error {
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}
	for _, f := range entries {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".go") {
			continue
		}
		src := filepath.Join(srcDir, f.Name())
		dst := filepath.Join(dstDir, f.Name())
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0644); err != nil {
			return err
		}
	}
	return nil
}

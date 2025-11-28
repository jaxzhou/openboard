package utils

import (
	"regexp"
	"strings"
)

// SQLInjectionProtection SQL注入防护
type SQLInjectionProtection struct {
	// 危险的SQL关键字
	dangerousKeywords []string
	// 危险的SQL字符
	dangerousChars []string
	// SQL关键字正则
	sqlKeywordRegex *regexp.Regexp
	// 注释正则
	commentRegex *regexp.Regexp
}

// NewSQLInjectionProtection 创建SQL注入防护实例
func NewSQLInjectionProtection() *SQLInjectionProtection {
	dangerousKeywords := []string{
		"DROP", "DELETE", "INSERT", "UPDATE", "ALTER", "CREATE", "TRUNCATE",
		"EXEC", "EXECUTE", "UNION", "MERGE", "GRANT", "REVOKE", "SHUTDOWN",
		"KILL", "LOAD", "OUTFILE", "DUMPFILE", "INFILE", "REPLACE", "HANDLER",
		"LOAD_DATA", "RENAME", "BACKUP", "RESTORE", "MASTER", "RESET",
		"FLUSH", "SHOW", "DESCRIBE", "EXPLAIN", "INFORMATION_SCHEMA",
		"MYSQL", "PERFORMANCE_SCHEMA", "SYS", "BENCHMARK", "SLEEP",
		"USER()", "DATABASE()", "VERSION()", "CURRENT_USER",
		"SYSTEM_USER", "SESSION_USER", "@@GLOBAL", "@@SESSION",
		"INTO_OUTFILE", "INTO_DUMPFILE", "LOAD_FILE", "CONCAT", "CHAR",
		"ASCII", "ORD", "HEX", "UNHEX", "MD5", "SHA1", "SHA2", "PASSWORD",
		"ENCRYPT", "COMPRESS", "UNCOMPRESS", "RAND", "UUID", "UUID_SHORT",
		"CONNECTION_ID", "LAST_INSERT_ID", "FOUND_ROWS", "ROW_COUNT",
		"GET_LOCK", "RELEASE_LOCK", "IS_FREE_LOCK", "IS_USED_LOCK",
		"USER", "CURRENT_USER", "SESSION_USER", "SYSTEM_USER",
		"DATABASE", "SCHEMA", "VERSION", "NOW", "CURRENT_DATE", "CURRENT_TIME",
		"CURRENT_TIMESTAMP", "LOCALTIME", "LOCALTIMESTAMP", "SYSDATE", "UNIX_TIMESTAMP",
		"FROM_UNIXTIME", "UTC_DATE", "UTC_TIME", "UTC_TIMESTAMP", "CURDATE", "CURTIME",
		"DATE_ADD", "DATE_SUB", "ADDDATE", "SUBDATE", "DATEDIFF", "TIMEDIFF",
		"TIMESTAMPADD", "TIMESTAMPDIFF", "PERIOD_ADD", "PERIOD_DIFF", "TO_DAYS",
		"FROM_DAYS", "DAYOFYEAR", "WEEKOFYEAR", "YEARWEEK", "WEEKDAY", "DAYOFWEEK",
		"DAYNAME", "MONTHNAME", "STR_TO_DATE", "DATE_FORMAT", "TIME_FORMAT",
		"EXTRACT", "SEC_TO_TIME", "TIME_TO_SEC", "MAKEDATE", "MAKETIME",
		"QUARTER", "HOUR", "MINUTE", "SECOND", "MICROSECOND", "DAY", "MONTH", "YEAR",
		"WEEK", "DAYOFMONTH", "DAYOFWEEK", "DAYOFYEAR", "LAST_DAY",
		"IF", "IFNULL", "NULLIF", "COALESCE", "CASE", "WHEN", "THEN", "ELSE", "END",
		"CAST", "CONVERT", "BINARY", "CHARACTER", "SET", "COLLATE", "DEFAULT",
		"PRIMARY", "KEY", "FOREIGN", "REFERENCES", "UNIQUE", "CHECK", "CONSTRAINT",
		"INDEX", "FULLTEXT", "SPATIAL", "HASH", "BTREE", "RTREE", "CLUSTERED",
		"NONCLUSTERED", "TEMPORARY", "TEMP", "MEMORY", "ENGINE", "AUTO_INCREMENT",
		"DEFAULT_CHARSET", "COLLATION", "ROW_FORMAT", "KEY_BLOCK_SIZE", "COMMENT",
		"VISIBLE", "INVISIBLE", "ALGORITHM", "LOCK", "DEFINER", "SQL SECURITY",
		"INVOKER", "DETERMINISTIC", "NO SQL", "READS SQL DATA", "MODIFIES SQL DATA",
		"CONTAINS SQL", "LANGUAGE SQL", "EXTERNAL", "PARAMETER", "SQL DATA",
		"RETURNS", "DETERMINISTIC", "CONTAINS", "MODIFIES", "READS", "NO",
		"BEGIN", "COMMIT", "ROLLBACK", "TRANSACTION", "START", "WORK", "CHAIN",
		"RELEASE", "SAVEPOINT", "LOCK", "TABLES", "UNLOCK", "TABLES", "READ",
		"WRITE", "LOCAL", "LOW_PRIORITY", "CONCURRENT", "IGNORE", "REPLACE",
		"DELAYED", "HIGH_PRIORITY", "SQL_BUFFER_RESULT", "SQL_CACHE", "SQL_NO_CACHE",
		"SQL_CALC_FOUND_ROWS", "STRAIGHT_JOIN", "SQL_BIG_RESULT", "SQL_SMALL_RESULT",
		"MAX_STATEMENT_TIME", "RESOURCE_GROUP", "FOR", "UPDATE", "SHARE", "MODE",
	}

	dangerousChars := []string{
		";", "--", "/*", "*/", "xp_", "sp_", "0x", "0X", "UNION", "SELECT",
		"INSERT", "UPDATE", "DELETE", "DROP", "CREATE", "ALTER", "EXEC", "EXECUTE",
	}

	// 编译正则表达式
	sqlKeywordRegex := regexp.MustCompile(`(?i)\b(DROP|DELETE|INSERT|UPDATE|ALTER|CREATE|TRUNCATE|EXEC|EXECUTE|UNION|MERGE|GRANT|REVOKE|SHUTDOWN|KILL|LOAD|OUTFILE|DUMPFILE|INFILE|REPLACE|HANDLER|LOAD_DATA|RENAME|BACKUP|RESTORE|MASTER|RESET|FLUSH|SHOW|DESCRIBE|EXPLAIN|INFORMATION_SCHEMA|MYSQL|PERFORMANCE_SCHEMA|SYS|BENCHMARK|SLEEP|USER\(\)|DATABASE\(\)|VERSION\(\)|CURRENT_USER|SYSTEM_USER|SESSION_USER|@@GLOBAL|@@SESSION|INTO_OUTFILE|INTO_DUMPFILE|LOAD_FILE|CONCAT|CHAR|ASCII|ORD|HEX|UNHEX|MD5|SHA1|SHA2|PASSWORD|ENCRYPT|COMPRESS|UNCOMPRESS|RAND|UUID|UUID_SHORT|CONNECTION_ID|LAST_INSERT_ID|FOUND_ROWS|ROW_COUNT|GET_LOCK|RELEASE_LOCK|IS_FREE_LOCK|IS_USED_LOCK)\b`)

	commentRegex := regexp.MustCompile(`(?s)/\*.*?\*/|--.*?$`)

	return &SQLInjectionProtection{
		dangerousKeywords: dangerousKeywords,
		dangerousChars:    dangerousChars,
		sqlKeywordRegex:   sqlKeywordRegex,
		commentRegex:      commentRegex,
	}
}

// ValidateSQL 验证SQL是否安全
func (sip *SQLInjectionProtection) ValidateSQL(sql string) error {
	if sql == "" {
		return nil
	}

	// 移除前后空白字符
	sql = strings.TrimSpace(sql)
	if sql == "" {
		return nil
	}

	// 1. 检查SQL长度
	if len(sql) > 10000 {
		return &SQLInjectionError{
			Type:    "SQL_TOO_LONG",
			Message: "SQL语句过长",
			SQL:     sql,
		}
	}

	// 2. 移除注释并检查是否还有内容
	sqlWithoutComments := sip.commentRegex.ReplaceAllString(sql, "")
	if strings.TrimSpace(sqlWithoutComments) == "" {
		return &SQLInjectionError{
			Type:    "ONLY_COMMENTS",
			Message: "SQL语句只包含注释",
			SQL:     sql,
		}
	}

	// 3. 检查危险的SQL关键字
	if sip.sqlKeywordRegex.MatchString(sql) {
		matches := sip.sqlKeywordRegex.FindAllString(sql, -1)
		return &SQLInjectionError{
			Type:    "DANGEROUS_KEYWORDS",
			Message: "SQL语句包含危险关键字: " + strings.Join(matches, ", "),
			SQL:     sql,
		}
	}

	// 4. 检查多语句执行（分号）
	if strings.Count(sql, ";") > 1 || (strings.Contains(sql, ";") && !strings.HasSuffix(strings.TrimSpace(sql), ";")) {
		return &SQLInjectionError{
			Type:    "MULTIPLE_STATEMENTS",
			Message: "不允许执行多个SQL语句",
			SQL:     sql,
		}
	}

	// 5. 检查UNION注入
	if sip.checkUnionInjection(sql) {
		return &SQLInjectionError{
			Type:    "UNION_INJECTION",
			Message: "检测到UNION注入攻击",
			SQL:     sql,
		}
	}

	// 6. 检查布尔盲注
	if sip.checkBooleanBlindInjection(sql) {
		return &SQLInjectionError{
			Type:    "BOOLEAN_BLIND_INJECTION",
			Message: "检测到布尔盲注攻击",
			SQL:     sql,
		}
	}

	// 7. 检查时间盲注
	if sip.checkTimeBasedBlindInjection(sql) {
		return &SQLInjectionError{
			Type:    "TIME_BLIND_INJECTION",
			Message: "检测到时间盲注攻击",
			SQL:     sql,
		}
	}

	return nil
}

// checkUnionInjection 检查UNION注入
func (sip *SQLInjectionProtection) checkUnionInjection(sql string) bool {
	upperSQL := strings.ToUpper(sql)
	
	// 检查UNION SELECT模式
	unionSelectRegex := regexp.MustCompile(`(?i)UNION.*SELECT`)
	if unionSelectRegex.MatchString(upperSQL) {
		return true
	}

	// 检查UNION ALL SELECT模式
	unionAllSelectRegex := regexp.MustCompile(`(?i)UNION\s+ALL.*SELECT`)
	if unionAllSelectRegex.MatchString(upperSQL) {
		return true
	}

	return false
}

// checkBooleanBlindInjection 检查布尔盲注
func (sip *SQLInjectionProtection) checkBooleanBlindInjection(sql string) bool {
	upperSQL := strings.ToUpper(sql)
	
	// 检查常见的布尔盲注模式
	patterns := []string{
		`AND\s+1=1`,
		`OR\s+1=1`,
		`AND\s+'1'='1'`,
		`OR\s+'1'='1'`,
		`AND\s+TRUE`,
		`OR\s+TRUE`,
		`AND\s+FALSE`,
		`OR\s+FALSE`,
		`AND\s+1`,
		`OR\s+1`,
		`AND\s+0`,
		`OR\s+0`,
	}

	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, upperSQL); matched {
			return true
		}
	}

	return false
}

// checkTimeBasedBlindInjection 检查时间盲注
func (sip *SQLInjectionProtection) checkTimeBasedBlindInjection(sql string) bool {
	upperSQL := strings.ToUpper(sql)
	
	// 检查时间盲注模式
	patterns := []string{
		`SLEEP\s*\(`,
		`BENCHMARK\s*\(`,
		`WAITFOR\s+DELAY`,
		`PG_SLEEP\s*\(`,
		`DBMS_LOCK\.SLEEP`,
		`COUNT\s*\(\*\)\s*FROM\s+.*\s*WHERE\s+.*SLEEP`,
	}

	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, upperSQL); matched {
			return true
		}
	}

	return false
}

// SanitizeSQL 清理SQL输入
func (sip *SQLInjectionProtection) SanitizeSQL(sql string) string {
	if sql == "" {
		return sql
	}

	// 移除注释
	sql = sip.commentRegex.ReplaceAllString(sql, " ")
	
	// 移除多余的分号
	sql = regexp.MustCompile(`;+`).ReplaceAllString(sql, ";")
	
	// 移除前后空白
	sql = strings.TrimSpace(sql)
	
	return sql
}

// IsSelectQuery 检查是否为SELECT查询
func (sip *SQLInjectionProtection) IsSelectQuery(sql string) bool {
	if sql == "" {
		return false
	}

	upperSQL := strings.ToUpper(strings.TrimSpace(sql))
	
	// 检查是否以SELECT开头
	selectRegex := regexp.MustCompile(`^SELECT\s+`)
	return selectRegex.MatchString(upperSQL)
}

// GetAllowedOperations 获取允许的SQL操作
func (sip *SQLInjectionProtection) GetAllowedOperations() []string {
	return []string{"SELECT", "WITH", "SHOW", "DESCRIBE", "EXPLAIN"}
}

// SQLInjectionError SQL注入错误
type SQLInjectionError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	SQL     string `json:"sql,omitempty"`
}

func (e *SQLInjectionError) Error() string {
	return e.Message
}
package database

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(dbPath string) *sql.DB {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		panic(fmt.Sprintf("无法连接数据库: %v", err))
	}

	if err = db.Ping(); err != nil {
		panic(fmt.Sprintf("数据库连接测试失败: %v", err))
	}

	fmt.Println("数据库连接成功")
	return db
}

func RunMigrations(db *sql.DB) {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS material_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_code TEXT NOT NULL UNIQUE,
			batch_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			responsible_person TEXT NOT NULL,
			batch_date TEXT NOT NULL,
			total_quantity INTEGER DEFAULT 0,
			remaining_quantity INTEGER DEFAULT 0,
			expiry_date TEXT,
			source TEXT,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS sorting_lists (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			list_code TEXT NOT NULL UNIQUE,
			list_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			responsible_person TEXT NOT NULL,
			sorting_date TEXT NOT NULL,
			batch_id INTEGER NOT NULL,
			total_packages INTEGER DEFAULT 0,
			sorted_packages INTEGER DEFAULT 0,
			accuracy_rate REAL DEFAULT 0,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (batch_id) REFERENCES material_batches(id)
		)`,

		`CREATE TABLE IF NOT EXISTS material_packages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			package_code TEXT NOT NULL UNIQUE,
			package_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			responsible_person TEXT NOT NULL,
			pack_date TEXT NOT NULL,
			batch_id INTEGER NOT NULL,
			sorting_list_id INTEGER,
			community_id INTEGER,
			quantity INTEGER DEFAULT 0,
			package_type TEXT,
			weight REAL DEFAULT 0,
			is_mixed_batch INTEGER DEFAULT 0,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (batch_id) REFERENCES material_batches(id),
			FOREIGN KEY (sorting_list_id) REFERENCES sorting_lists(id)
		)`,

		`CREATE TABLE IF NOT EXISTS community_quotas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			quota_code TEXT NOT NULL UNIQUE,
			quota_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			responsible_person TEXT NOT NULL,
			community_name TEXT NOT NULL,
			community_level TEXT NOT NULL,
			batch_id INTEGER NOT NULL,
			allocated_quantity INTEGER DEFAULT 0,
			received_quantity INTEGER DEFAULT 0,
			demand_level INTEGER DEFAULT 1,
			historical_difference REAL DEFAULT 0,
			suggested_quantity INTEGER DEFAULT 0,
			is_over_issued INTEGER DEFAULT 0,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (batch_id) REFERENCES material_batches(id)
		)`,

		`CREATE TABLE IF NOT EXISTS outbound_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			record_code TEXT NOT NULL UNIQUE,
			record_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			responsible_person TEXT NOT NULL,
			outbound_date TEXT NOT NULL,
			batch_id INTEGER NOT NULL,
			package_id INTEGER,
			community_id INTEGER,
			quantity INTEGER DEFAULT 0,
			receiver_name TEXT,
			receiver_phone TEXT,
			destination TEXT,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (batch_id) REFERENCES material_batches(id),
			FOREIGN KEY (package_id) REFERENCES material_packages(id)
		)`,

		`CREATE TABLE IF NOT EXISTS receipt_vouchers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			voucher_code TEXT NOT NULL UNIQUE,
			voucher_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			responsible_person TEXT NOT NULL,
			receipt_date TEXT NOT NULL,
			package_id INTEGER NOT NULL,
			outbound_record_id INTEGER,
			community_name TEXT NOT NULL,
			receiver_name TEXT NOT NULL,
			receiver_id_card TEXT,
			received_quantity INTEGER DEFAULT 0,
			expected_quantity INTEGER DEFAULT 0,
			difference_quantity INTEGER DEFAULT 0,
			signature_image TEXT,
			is_complete INTEGER DEFAULT 0,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (package_id) REFERENCES material_packages(id),
			FOREIGN KEY (outbound_record_id) REFERENCES outbound_records(id)
		)`,

		`CREATE TABLE IF NOT EXISTS difference_sheets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sheet_code TEXT NOT NULL UNIQUE,
			sheet_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			responsible_person TEXT NOT NULL,
			report_date TEXT NOT NULL,
			voucher_id INTEGER NOT NULL,
			package_id INTEGER,
			expected_quantity INTEGER DEFAULT 0,
			actual_quantity INTEGER DEFAULT 0,
			difference_quantity INTEGER DEFAULT 0,
			difference_type TEXT,
			difference_reason TEXT,
			handler TEXT,
			handle_deadline TEXT,
			handle_result TEXT,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (voucher_id) REFERENCES receipt_vouchers(id),
			FOREIGN KEY (package_id) REFERENCES material_packages(id)
		)`,

		`CREATE TABLE IF NOT EXISTS status_transitions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			transition_code TEXT NOT NULL UNIQUE,
			entity_type TEXT NOT NULL,
			entity_id INTEGER NOT NULL,
			from_status TEXT NOT NULL,
			to_status TEXT NOT NULL,
			operator TEXT NOT NULL,
			operate_time TEXT NOT NULL,
			reason TEXT,
			remark TEXT,
			created_at TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS rule_configs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			rule_code TEXT NOT NULL UNIQUE,
			rule_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			rule_type TEXT NOT NULL,
			rule_value TEXT NOT NULL,
			threshold REAL DEFAULT 0,
			description TEXT,
			is_enabled INTEGER DEFAULT 1,
			responsible_person TEXT,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS exception_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			event_code TEXT NOT NULL UNIQUE,
			event_name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			event_type TEXT NOT NULL,
			severity TEXT NOT NULL DEFAULT 'medium',
			entity_type TEXT,
			entity_id INTEGER,
			trigger_field TEXT,
			trigger_value TEXT,
			threshold_value REAL,
			handler TEXT,
			handle_deadline TEXT,
			handle_time TEXT,
			handle_result TEXT,
			responsible_person TEXT,
			related_batch_id INTEGER,
			remark TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS audit_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			log_code TEXT NOT NULL UNIQUE,
			action_type TEXT NOT NULL,
			entity_type TEXT NOT NULL,
			entity_id INTEGER,
			entity_code TEXT,
			operator TEXT NOT NULL,
			operate_time TEXT NOT NULL,
			old_value TEXT,
			new_value TEXT,
			ip_address TEXT,
			user_agent TEXT,
			remark TEXT,
			created_at TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS statistics_snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			snapshot_code TEXT NOT NULL UNIQUE,
			snapshot_type TEXT NOT NULL,
			snapshot_date TEXT NOT NULL,
			batch_id INTEGER,
			community_id INTEGER,
			metric_name TEXT NOT NULL,
			metric_value REAL NOT NULL,
			dimension TEXT,
			source_count INTEGER DEFAULT 0,
			source_ids TEXT,
			remark TEXT,
			created_at TEXT NOT NULL
		)`,
	}

	for i, migration := range migrations {
		_, err := db.Exec(migration)
		if err != nil {
			panic(fmt.Sprintf("迁移 %d 失败: %v", i+1, err))
		}
	}

	fmt.Println("数据库迁移完成")
}

func ClearAllTables(db *sql.DB) {
	tables := []string{
		"statistics_snapshots",
		"audit_logs",
		"exception_events",
		"rule_configs",
		"status_transitions",
		"difference_sheets",
		"receipt_vouchers",
		"outbound_records",
		"community_quotas",
		"material_packages",
		"sorting_lists",
		"material_batches",
	}

	for _, table := range tables {
		_, err := db.Exec(fmt.Sprintf("DELETE FROM %s", table))
		if err != nil {
			fmt.Printf("清空表 %s 失败: %v\n", table, err)
		}
	}
	fmt.Println("所有表数据已清空")
}

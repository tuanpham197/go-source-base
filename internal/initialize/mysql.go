package initialize

import (
	"fmt"
	"time"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func checkErrorPanic(err error, errString string) {
	if err != nil {
		global.Logger.Error(errString, zap.Error(err))
		panic(err)
	}
}

func InitMySql() {
	m := global.Config.Mysql

	dsn := "%s:%s@tcp(%s:%v)/%s?charset=utf8mb4&parseTime=True&loc=Local"
	var s = fmt.Sprintf(dsn, m.Username, m.Password, m.Host, m.Port, m.Dbname)
	db, err := gorm.Open(mysql.Open(s), &gorm.Config{
		SkipDefaultTransaction: false,
	})

	checkErrorPanic(err, "Init mysql error")

	global.Logger.Info("Initializing  MySql Successfully")
	global.Mdb = db

	//migrateTables()
	//set pool
	SetPool()
}

func SetPool() {
	m := global.Config.Mysql
	sqlDb, err := global.Mdb.DB()

	if err != nil {
		fmt.Printf("mysql error: %s::", err)
	}

	//
	sqlDb.SetConnMaxIdleTime(time.Duration(m.MaxIdleConns))

	// giới hạn kết nối tối đa, kiểm soát tài nguyên tránh quá tải
	// nếu vượt khỏi setting các kết nối mới phải chờ đợi khi kết nối trước được đóng
	sqlDb.SetMaxOpenConns(m.MaxOpenConns)

	// Kết nối tồn tại hơn thời gian life time sẽ bị đóng loại bỏ khỏi pool
	// sẽ được mở ra lại nếu cần thiết
	// tránh rỏ rỉ bộ nhớ
	sqlDb.SetConnMaxLifetime(time.Duration(m.ConnectMaxLifeTime))
}

// func genTableDao() {
// 	g := gen.NewGenerator(gen.Config{
// 		OutPath: "./internal/models",
// 		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface, // generate mode
// 	})

// 	// gormdb, _ := gorm.Open(mysql.Open("root:@(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=True&loc=Local"))
// 	g.UseDB(global.Mdb) // reuse your gorm db
// 	g.GenerateModel("go_crm_user")

// 	// Generate basic type-safe DAO API for struct `model.User` following conventions
// 	//g.ApplyBasic(model.User{})

// 	// Generate Type Safe API with Dynamic SQL defined on Querier interface for `model.User` and `model.Company`
// 	//g.ApplyInterface(func(Querier) {}, model.User{}, model.Company{})

// 	// Generate the code
// 	g.Execute()
// }

func migrateTables() {
	err := global.Mdb.AutoMigrate(
	// &model.GoCrmUser{},
	)

	if err != nil {
		global.Logger.Error("Migration fails", zap.Error(err))
		fmt.Println("Migragrion table fails :: ", err)
	}
}

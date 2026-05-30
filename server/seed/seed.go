package seed

import (
	"ordering-system/model"
	"ordering-system/repository"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	tableRepo := repository.NewTableRepo(db)
	dishRepo := repository.NewDishRepo(db)

	seedTables(tableRepo)
	seedCategories(dishRepo)
	seedDishes(dishRepo)
}

func seedTables(repo *repository.TableRepo) {
	tables := []model.Table{
		{ID: "t_a01", TableNo: "A01", RoomName: "大厅", SeatCount: 4, Status: "idle"},
		{ID: "t_a02", TableNo: "A02", RoomName: "大厅", SeatCount: 4, Status: "idle"},
		{ID: "t_b01", TableNo: "B01", RoomName: "包间1", SeatCount: 6, Status: "idle"},
		{ID: "t_b02", TableNo: "B02", RoomName: "包间2", SeatCount: 8, Status: "idle"},
	}

	for _, t := range tables {
		if _, err := repo.GetByID(t.ID); err != nil {
			if err := repo.Create(&t); err != nil {
				zap.L().Error("seed table failed", zap.String("id", t.ID), zap.Error(err))
			}
		}
	}
}

func seedCategories(repo *repository.DishRepo) {
	categories := []model.DishCategory{
		{Name: "热门推荐", Sort: 1, Icon: "🔥"},
		{Name: "招牌菜", Sort: 2, Icon: "⭐"},
		{Name: "川菜", Sort: 3, Icon: "🌶️"},
		{Name: "粤菜", Sort: 4, Icon: "🥘"},
		{Name: "汤品", Sort: 5, Icon: "🍲"},
		{Name: "主食", Sort: 6, Icon: "🍚"},
		{Name: "饮品", Sort: 7, Icon: "🥤"},
	}

	for _, c := range categories {
		if err := repo.CreateCategory(&c); err != nil {
			zap.L().Error("seed category failed", zap.String("name", c.Name), zap.Error(err))
		}
	}
}

func seedDishes(repo *repository.DishRepo) {
	dishes := []model.Dish{
		{CategoryID: 1, Name: "鱼香肉丝", Description: "经典川菜，酸甜微辣", Price: decimal.NewFromFloat(38.00), Image: "", Sales: 1256, Status: "on", SpicyLevel: 2, Tags: "川菜,下饭"},
		{CategoryID: 1, Name: "宫保鸡丁", Description: "花生米配鸡丁，香辣可口", Price: decimal.NewFromFloat(42.00), Image: "", Sales: 987, Status: "on", SpicyLevel: 2, Tags: "川菜,经典"},
		{CategoryID: 2, Name: "白切鸡", Description: "正宗粤式白切鸡，嫩滑鲜美", Price: decimal.NewFromFloat(58.00), Image: "", Sales: 856, Status: "on", SpicyLevel: 0, Tags: "粤菜,招牌"},
		{CategoryID: 3, Name: "水煮鱼", Description: "麻辣鲜香，鱼片嫩滑", Price: decimal.NewFromFloat(68.00), Image: "", Sales: 743, Status: "on", SpicyLevel: 3, Tags: "川菜,麻辣"},
		{CategoryID: 3, Name: "麻婆豆腐", Description: "麻辣鲜香，豆腐入味", Price: decimal.NewFromFloat(28.00), Image: "", Sales: 1122, Status: "on", SpicyLevel: 3, Tags: "川菜,下饭"},
		{CategoryID: 5, Name: "番茄蛋汤", Description: "酸甜开胃，营养丰富", Price: decimal.NewFromFloat(22.00), Image: "", Sales: 678, Status: "on", SpicyLevel: 0, Tags: "汤品,清淡"},
		{CategoryID: 6, Name: "扬州炒饭", Description: "粒粒分明，蛋香四溢", Price: decimal.NewFromFloat(25.00), Image: "", Sales: 890, Status: "on", SpicyLevel: 0, Tags: "主食,炒饭"},
		{CategoryID: 7, Name: "鲜榨橙汁", Description: "新鲜橙子现榨，维C满满", Price: decimal.NewFromFloat(18.00), Image: "", Sales: 534, Status: "on", SpicyLevel: 0, Tags: "饮品,鲜榨"},
	}

	for _, d := range dishes {
		if err := repo.CreateDish(&d); err != nil {
			zap.L().Error("seed dish failed", zap.String("name", d.Name), zap.Error(err))
		}
	}
}

## 1. 架构设计

```mermaid
graph TD
    subgraph "前端层 (Vue3 + Vite)"
        A["手机微端页面"]
        B["扫码进入页"]
        C["菜单浏览页"]
        D["购物车组件"]
        E["订单确认页"]
        F["订单成功页"]
        G["WebSocket 客户端"]
        H["状态管理 (Pinia)"]
    end
    
    subgraph "网关层 (Nginx)"
        I["HTTP 反向代理"]
        J["WebSocket 代理"]
    end
    
    subgraph "后端服务层 (Go + Gin)"
        K["HTTP API 服务"]
        L["WebSocket 服务"]
        M["购物车管理模块"]
        N["订单管理模块"]
        O["菜品管理模块"]
        P["桌号管理模块"]
    end
    
    subgraph "数据层"
        Q["Redis<br/>购物车缓存<br/>会话管理<br/>实时消息"]
        R["MySQL<br/>菜品数据<br/>订单数据<br/>桌号数据"]
    end
    
    subgraph "外部系统"
        S["厨房通知系统"]
        T["支付系统 (二期)"]
    end
    
    A -->|HTTP/WebSocket| I
    I -->|HTTP| K
    J -->|WebSocket| L
    K --> M
    K --> N
    K --> O
    K --> P
    L --> M
    M <-->|读写缓存| Q
    N <-->|持久化| R
    O <-->|查询| R
    P <-->|查询| R
    N -->|通知| S
```

## 2. 技术描述

### 2.1 前端技术栈
- **框架**: Vue 3.4 + TypeScript 5.0
- **构建工具**: Vite 5.0
- **路由**: Vue Router 4
- **状态管理**: Pinia 2
- **样式**: Tailwind CSS 3
- **WebSocket**: 原生 WebSocket API + 重连机制
- **HTTP 请求**: Axios
- **图标**: Lucide Vue

### 2.2 后端技术栈
- **语言**: Go 1.21
- **Web 框架**: Gin 1.9
- **WebSocket**: gorilla/websocket
- **ORM**: GORM 1.26
- **Redis 客户端**: go-redis v9
- **MySQL 驱动**: GORM MySQL Driver
- **配置管理**: Viper
- **日志**: Zap

### 2.3 数据库
- **MySQL 8.0**: 持久化存储菜品、订单、桌号等核心数据
- **Redis 7.0**: 
  - 购物车实时数据缓存（Hash 结构）
  - WebSocket 会话管理（Set 结构）
  - 实时消息发布订阅（Pub/Sub）
  - 分布式锁防止重复提交

### 2.4 项目初始化

#### 前端项目初始化
```bash
npm init vite-init@latest -y . -- --template vue-ts --force
```

#### 后端项目初始化
```bash
go mod init github.com/restaurant/ordering-system
go get -u github.com/gin-gonic/gin
go get -u github.com/gorilla/websocket
go get -u gorm.io/gorm
go get -u gorm.io/driver/mysql
go get -u github.com/redis/go-redis/v9
go get -u github.com/spf13/viper
go get -u go.uber.org/zap
```

## 3. 路由定义

### 3.1 前端路由

| 路由 | 页面 | 说明 |
|-------|---------|------|
| /scan/:tableId | 扫码进入页 | 扫描二维码后进入，参数 tableId 为桌号 |
| /menu/:tableId | 菜单浏览页 | 显示菜品列表和分类 |
| /order/:tableId | 订单确认页 | 确认订单并提交 |
| /order/success/:orderId | 订单成功页 | 显示订单详情 |
| / | 首页（桌号选择） | 开发测试用，可输入桌号模拟扫码 |

### 3.2 后端 API 路由

| 方法 | 路由 | 说明 |
|------|------|------|
| GET | /api/health | 健康检查 |
| GET | /api/tables/:tableId | 获取桌号信息 |
| GET | /api/categories | 获取菜品分类列表 |
| GET | /api/dishes | 获取菜品列表（支持分类筛选） |
| GET | /api/dishes/:id | 获取菜品详情 |
| GET | /api/cart/:tableId | 获取购物车内容 |
| POST | /api/cart/:tableId/add | 添加菜品到购物车 |
| POST | /api/cart/:tableId/update | 更新购物车菜品数量 |
| POST | /api/cart/:tableId/remove | 从购物车移除菜品 |
| POST | /api/cart/:tableId/clear | 清空购物车 |
| POST | /api/orders | 提交订单 |
| GET | /api/orders/:orderId | 获取订单详情 |
| GET | /ws/ordering/:tableId/:userId | WebSocket 连接端点 |

## 4. API 定义

### 4.1 数据类型定义

```typescript
// 桌号信息
interface Table {
  id: string;
  tableNo: string;
  roomName: string;
  seatCount: number;
  status: 'available' | 'occupied' | 'reserved';
}

// 菜品分类
interface Category {
  id: number;
  name: string;
  sort: number;
  icon: string;
}

// 菜品
interface Dish {
  id: number;
  categoryId: number;
  name: string;
  description: string;
  price: number;
  image: string;
  sales: number;
  status: 'on' | 'off';
  spicyLevel?: number;
  tags?: string[];
}

// 购物车项
interface CartItem {
  dishId: number;
  dish: Dish;
  quantity: number;
  addedBy: string;
  addedAt: number;
}

// 购物车
interface Cart {
  tableId: string;
  items: CartItem[];
  totalAmount: number;
  totalCount: number;
  updatedAt: number;
}

// 订单项
interface OrderItem {
  dishId: number;
  dishName: string;
  price: number;
  quantity: number;
  subtotal: number;
  addedBy: string;
}

// 订单
interface Order {
  id: string;
  tableId: string;
  tableNo: string;
  roomName: string;
  items: OrderItem[];
  totalAmount: number;
  status: 'pending' | 'confirmed' | 'preparing' | 'served' | 'completed' | 'cancelled';
  customerCount: number;
  remark: string;
  submittedBy: string;
  createdAt: number;
  updatedAt: number;
}

// WebSocket 消息
interface WsMessage {
  type: 'cart_updated' | 'item_added' | 'item_removed' | 'item_updated' | 'cart_cleared' | 'order_submitted' | 'ping' | 'pong';
  data: any;
  timestamp: number;
}
```

### 4.2 请求/响应示例

#### 添加购物车请求
```json
POST /api/cart/A01/add
{
  "dishId": 1001,
  "quantity": 2,
  "userId": "user_abc123",
  "userName": "张三"
}
```

#### 添加购物车响应
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "tableId": "A01",
    "items": [...],
    "totalAmount": 128.00,
    "totalCount": 5
  }
}
```

#### WebSocket 消息（购物车更新推送）
```json
{
  "type": "item_added",
  "data": {
    "dishId": 1001,
    "dishName": "鱼香肉丝",
    "quantity": 1,
    "addedBy": "张三",
    "cart": { ... }
  },
  "timestamp": 1717084800000
}
```

## 5. 服务器架构图

```mermaid
graph TD
    subgraph "接入层"
        Router["Gin Router"]
        WS["WebSocket Hub"]
    end
    
    subgraph "控制层 (Controller)"
        TableCtrl["TableController"]
        DishCtrl["DishController"]
        CartCtrl["CartController"]
        OrderCtrl["OrderController"]
        WSCtrl["WebSocketController"]
    end
    
    subgraph "服务层 (Service)"
        TableSvc["TableService"]
        DishSvc["DishService"]
        CartSvc["CartService"]
        OrderSvc["OrderService"]
        WSSvc["WebSocketService"]
    end
    
    subgraph "数据访问层 (Repository)"
        TableRepo["TableRepository"]
        DishRepo["DishRepository"]
        OrderRepo["OrderRepository"]
    end
    
    subgraph "基础设施"
        MySQL["MySQL<br/>GORM"]
        Redis["Redis<br/>go-redis"]
        PubSub["Redis Pub/Sub"]
        Lock["分布式锁"]
    end
    
    Router --> TableCtrl
    Router --> DishCtrl
    Router --> CartCtrl
    Router --> OrderCtrl
    WS --> WSCtrl
    
    TableCtrl --> TableSvc
    DishCtrl --> DishSvc
    CartCtrl --> CartSvc
    OrderCtrl --> OrderSvc
    WSCtrl --> WSSvc
    
    TableSvc --> TableRepo
    DishSvc --> DishRepo
    OrderSvc --> OrderRepo
    CartSvc --> Redis
    CartSvc --> Lock
    WSSvc --> PubSub
    WSSvc --> Redis
    
    TableRepo --> MySQL
    DishRepo --> MySQL
    OrderRepo --> MySQL
```

## 6. 数据模型

### 6.1 ER 图

```mermaid
erDiagram
    TABLE ||--o{ ORDERS : has
    ORDERS ||--|{ ORDER_ITEMS : contains
    DISH_CATEGORY ||--o{ DISH : has
    DISH ||--o{ ORDER_ITEMS : "ordered in"
    
    TABLE {
        varchar id PK "桌号ID"
        varchar table_no "桌号名称"
        varchar room_name "房间名称"
        int seat_count "座位数"
        varchar status "状态"
        datetime created_at
        datetime updated_at
    }
    
    DISH_CATEGORY {
        int id PK
        varchar name "分类名称"
        int sort "排序"
        varchar icon "图标"
        datetime created_at
        datetime updated_at
    }
    
    DISH {
        int id PK
        int category_id FK
        varchar name "菜品名称"
        text description "描述"
        decimal price "价格"
        varchar image "图片URL"
        int sales "销量"
        varchar status "状态"
        int spicy_level "辣度"
        varchar tags "标签"
        datetime created_at
        datetime updated_at
    }
    
    ORDERS {
        varchar id PK
        varchar table_id FK
        varchar table_no "桌号"
        varchar room_name "房间"
        decimal total_amount "总金额"
        varchar status "订单状态"
        int customer_count "用餐人数"
        text remark "备注"
        varchar submitted_by "提交人"
        datetime created_at
        datetime updated_at
    }
    
    ORDER_ITEMS {
        bigint id PK
        varchar order_id FK
        int dish_id FK
        varchar dish_name "菜品名称"
        decimal price "单价"
        int quantity "数量"
        decimal subtotal "小计"
        varchar added_by "添加人"
        datetime created_at
    }
```

### 6.2 DDL 语句

```sql
-- 桌号表
CREATE TABLE tables (
  id VARCHAR(32) PRIMARY KEY COMMENT '桌号ID',
  table_no VARCHAR(20) NOT NULL COMMENT '桌号名称',
  room_name VARCHAR(50) DEFAULT '' COMMENT '房间名称',
  seat_count INT DEFAULT 4 COMMENT '座位数',
  status VARCHAR(20) DEFAULT 'available' COMMENT '状态: available/occupied/reserved',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_status(status),
  UNIQUE KEY uk_table_no(table_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='桌号表';

-- 菜品分类表
CREATE TABLE dish_categories (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(50) NOT NULL COMMENT '分类名称',
  sort INT DEFAULT 0 COMMENT '排序',
  icon VARCHAR(100) DEFAULT '' COMMENT '图标',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_sort(sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜品分类表';

-- 菜品表
CREATE TABLE dishes (
  id INT AUTO_INCREMENT PRIMARY KEY,
  category_id INT NOT NULL COMMENT '分类ID',
  name VARCHAR(100) NOT NULL COMMENT '菜品名称',
  description TEXT COMMENT '菜品描述',
  price DECIMAL(10,2) NOT NULL COMMENT '价格',
  image VARCHAR(255) DEFAULT '' COMMENT '图片URL',
  sales INT DEFAULT 0 COMMENT '销量',
  status VARCHAR(20) DEFAULT 'on' COMMENT '状态: on/off',
  spicy_level TINYINT DEFAULT 0 COMMENT '辣度: 0不辣 1微辣 2中辣 3特辣',
  tags VARCHAR(255) DEFAULT '' COMMENT '标签,逗号分隔',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_category(category_id),
  INDEX idx_status(status),
  INDEX idx_sales(sales DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜品表';

-- 订单表
CREATE TABLE orders (
  id VARCHAR(32) PRIMARY KEY COMMENT '订单ID',
  table_id VARCHAR(32) NOT NULL COMMENT '桌号ID',
  table_no VARCHAR(20) NOT NULL COMMENT '桌号',
  room_name VARCHAR(50) DEFAULT '' COMMENT '房间',
  total_amount DECIMAL(10,2) NOT NULL COMMENT '总金额',
  status VARCHAR(20) DEFAULT 'pending' COMMENT '订单状态',
  customer_count INT DEFAULT 1 COMMENT '用餐人数',
  remark TEXT COMMENT '备注',
  submitted_by VARCHAR(50) DEFAULT '' COMMENT '提交人昵称',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_table(table_id),
  INDEX idx_status(status),
  INDEX idx_created(created_at DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单表';

-- 订单明细表
CREATE TABLE order_items (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  order_id VARCHAR(32) NOT NULL COMMENT '订单ID',
  dish_id INT NOT NULL COMMENT '菜品ID',
  dish_name VARCHAR(100) NOT NULL COMMENT '菜品名称(快照)',
  price DECIMAL(10,2) NOT NULL COMMENT '单价(快照)',
  quantity INT NOT NULL COMMENT '数量',
  subtotal DECIMAL(10,2) NOT NULL COMMENT '小计',
  added_by VARCHAR(50) DEFAULT '' COMMENT '添加人昵称',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_order(order_id),
  INDEX idx_dish(dish_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单明细表';

-- 初始化数据
INSERT INTO tables (id, table_no, room_name, seat_count, status) VALUES
('A01', 'A01', '大厅', 4, 'available'),
('A02', 'A02', '大厅', 4, 'available'),
('B01', 'B01', '包间1', 8, 'available'),
('B02', 'B02', '包间2', 10, 'available');

INSERT INTO dish_categories (name, sort, icon) VALUES
('热门推荐', 1, '🔥'),
('招牌菜', 2, '⭐'),
('川菜', 3, '🌶️'),
('粤菜', 4, '🥢'),
('汤品', 5, '🍲'),
('主食', 6, '🍚'),
('饮品', 7, '🥤');

INSERT INTO dishes (category_id, name, description, price, image, sales, status, spicy_level, tags) VALUES
(1, '鱼香肉丝', '经典川菜，酸甜微辣，下饭神器', 38.00, '', 1256, 'on', 1, '招牌,热销'),
(1, '宫保鸡丁', '鸡肉嫩滑，花生酥脆', 42.00, '', 987, 'on', 1, '热销'),
(2, '水煮鱼', '鲜嫩鱼片，麻辣过瘾', 88.00, '', 856, 'on', 3, '招牌,辣'),
(3, '麻婆豆腐', '麻辣鲜香，豆腐嫩滑', 28.00, '', 1123, 'on', 2, '辣'),
(4, '白切鸡', '皮脆肉嫩，原汁原味', 68.00, '', 567, 'on', 0, '清淡'),
(5, '番茄蛋汤', '家常美味，酸甜可口', 18.00, '', 2345, 'on', 0, '清淡'),
(6, '扬州炒饭', '粒粒分明，营养丰富', 22.00, '', 1567, 'on', 0, ''),
(7, '鲜榨橙汁', '新鲜橙子现榨', 18.00, '', 890, 'on', 0, '冷饮');
```

### 6.3 Redis 数据结构设计

#### 购物车数据 (Hash)
- Key: `cart:{tableId}`
- Fields:
  - `item:{dishId}` → JSON: `{quantity, addedBy, addedAt, dishName, price}`
  - `_updatedAt` → 时间戳
  - `_submitted` → 是否已提交订单

#### 在线用户 (Set)
- Key: `online:{tableId}`
- Value: `{userId}:{userName}`

#### WebSocket 消息订阅 (Pub/Sub)
- Channel: `table:{tableId}`
- 消息格式: JSON 格式的 WsMessage

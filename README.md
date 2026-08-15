# 即时配送末端路径实时调度系统

面向即时配送场景(外卖/同城快递)的末端路径实时调度系统，核心是把不断涌入的新订单智能分配给骑手并规划最优配送路线。

## 技术栈

### 后端
- **语言**: Go 1.21
- **框架**: Echo
- **数据库**: PostgreSQL 15
- **缓存**: Redis 7
- **算法**: 
  - 派单: 贪心策略 + 匈牙利算法
  - 路径规划: 最近邻启发式 + 2-opt局部优化
  - ETA预估: 考虑时段/区域因素

### 前端
- **框架**: Vue 3 + Vite
- **UI组件**: Element Plus
- **地图**: Leaflet
- **图表**: ECharts
- **状态管理**: Pinia

### 基础设施
- **容器化**: Docker + Docker Compose
- **反向代理**: Nginx

## 功能特性

### 骑手管理
- 骑手上线/下线
- GPS位置实时上报（模拟随机漂移）
- 载重容量管理
- 配送区域限制
- 状态管理: 空闲/配送中/休息中

### 订单接入
- 泊松分布随机生成订单
- 优先级: 普通/加急/VIP
- 订单状态流转: 待分配→已分配→取货中→配送中→已送达
- 超时告警

### 实时派单引擎
- **每隔10秒批处理派单**
- **匹配因素**:
  - 骑手到取货点距离
  - 骑手当前负载
  - 时间窗可行性
  - 公平性考虑
- **两种策略**:
  - 贪心策略: 每个订单独立找最优骑手
  - 全局优化: 匈牙利算法求解二部图最小成本匹配
- VIP/加急订单权重加倍

### 路径规划
- 取送货顺序约束（先取后送）
- 支持订单交叉配送
- 最近邻启发式初始化
- 2-opt局部优化
- 新订单动态插入最优位置

### ETA预估
- 基础模型: 直线距离÷平均速度(15km/h)
- 进阶模型:
  - 午高峰(11-13): 速度降30%
  - 晚高峰(17-19): 速度降25%
  - 商圈区域: 速度降20%

### 异常处理
- 骑手离线(GPS超2分钟): 订单重分配
- 订单取消: 路线重优化
- 骑手主动转单
- 商家出餐慢: 自动转派

### 调度Dashboard
- 地图视图: 骑手位置、订单点、规划路线
- 列表视图: 订单/骑手列表
- 告警面板: 超时/离线/未分配告警
- 支持手动派单

### KPI统计
- 准时率、平均配送时长
- 骑手平均负载、订单等待时间
- 小时/天趋势图
- 区域效率对比、骑手绩效排名

### 模拟器
- 可配置订单生成速率
- 热点区域设置
- 高峰时段设置
- 策略效果对比验证

## 快速开始

### 前置要求
- Docker
- Docker Compose

### 启动服务

```bash
# 克隆项目
cd delivery-dispatch

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps
```

### 访问地址

- **前端调度面板**: http://localhost
- **后端API**: http://localhost:8080
- **WebSocket**: ws://localhost/ws

### 使用流程

1. 访问调度面板 (http://localhost)
2. 点击左侧菜单"模拟器"
3. 配置参数（订单速率、骑手数量等）
4. 选择派单策略（贪心/匈牙利）
5. 点击"启动模拟"
6. 切换到"调度面板"查看实时地图和数据

## API接口

### 骑手管理
- `GET /api/riders` - 获取所有骑手
- `POST /api/riders` - 创建骑手
- `GET /api/riders/:id` - 获取骑手详情
- `POST /api/riders/:id/online` - 骑手上线
- `POST /api/riders/:id/offline` - 骑手下线
- `POST /api/riders/:id/rest` - 设置休息状态
- `POST /api/riders/:id/location` - 更新位置
- `GET /api/riders/:id/route` - 获取骑手路线

### 订单管理
- `GET /api/orders` - 获取所有订单
- `GET /api/orders/pending` - 获取待分配订单
- `POST /api/orders` - 创建订单
- `POST /api/orders/:id/assign` - 分配订单
- `POST /api/orders/:id/complete` - 完成订单
- `POST /api/orders/:id/cancel` - 取消订单
- `POST /api/orders/:id/transfer` - 转单

### 调度与模拟
- `POST /api/dispatch/strategy` - 设置派单策略
- `POST /api/dispatch/run` - 执行派单
- `POST /api/dispatch/simulator/start` - 启动模拟器
- `POST /api/dispatch/simulator/stop` - 停止模拟器
- `GET /api/dispatch/kpi` - 获取实时KPI
- `GET /api/dispatch/alerts` - 获取告警

## 项目结构

```
delivery-dispatch/
├── backend/                    # Go后端
│   ├── cmd/server/             # 主程序入口
│   ├── internal/
│   │   ├── config/            # 配置管理
│   │   ├── database/          # 数据库连接
│   │   ├── dispatch/          # 派单引擎和路径规划
│   │   ├── handlers/          # HTTP处理器
│   │   ├── models/            # 数据模型
│   │   ├── services/          # 业务逻辑
│   │   ├── utils/             # 工具函数
│   │   └── websocket/         # WebSocket管理
│   ├── migrations/            # 数据库迁移
│   ├── Dockerfile
│   └── go.mod
├── frontend/                   # Vue3前端
│   ├── src/
│   │   ├── views/             # 页面组件
│   │   ├── stores/            # Pinia状态管理
│   │   ├── router/            # 路由配置
│   │   └── utils/             # 工具函数
│   ├── Dockerfile
│   └── package.json
├── nginx/                      # Nginx配置
│   └── nginx.conf
├── docker-compose.yml
└── README.md
```

## 核心算法说明

### 派单算法

**贪心策略**:
- 按订单优先级排序
- 每个订单独立计算所有可用骑手的匹配分数
- 选择分数最高的骑手分配
- 时间复杂度: O(N*M)

**匈牙利算法**:
- 构建订单-骑手二部图
- 计算成本矩阵（负的匹配分数）
- 求解最小权匹配
- 时间复杂度: O(N³)

### 路径规划

**最近邻启发式**:
- 从骑手当前位置开始
- 每次选择最近的未访问节点
- 确保取货在送货之前

**2-opt优化**:
- 随机选择两条边进行交换
- 如果新路径更短则接受
- 迭代直到没有改进

## 扩展开发

### 本地开发后端

```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

### 本地开发前端

```bash
cd frontend
npm install
npm run dev
```

## License

MIT

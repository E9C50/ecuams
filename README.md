# UAMS 统一认证管理系统

一个基于Go语言开发的现代化统一认证管理系统，支持多种第三方平台登录和细粒度权限管理。

## 功能特性

### 🔐 认证功能
- 用户注册/登录
- JWT令牌认证
- 密码加密存储
- 忘记密码/重置密码
- 第三方平台登录（GitHub、微信、QQ）

### 👥 用户管理
- 用户资料管理
- 头像上传
- 密码修改
- 登录日志记录

### 🛡️ 权限管理
- 基于角色的访问控制（RBAC）
- 细粒度权限控制
- 角色和权限的动态分配
- 多客户端支持

### 🎨 现代化界面
- 响应式设计
- 简洁美观的UI
- 流畅的用户体验
- 移动端适配

## 技术栈

### 后端
- **Go 1.22** - 主要开发语言
- **Gin** - Web框架
- **GORM** - ORM框架
- **MySQL** - 主数据库
- **Redis** - 缓存和会话存储
- **JWT** - 身份认证
- **OAuth2** - 第三方登录

### 前端
- **Vue 3** - 前端框架
- **Element Plus** - UI组件库
- **Vite** - 构建工具
- **Pinia** - 状态管理
- **Vue Router** - 路由管理

## 项目结构

```
ecuams/
├── main.go                 # 应用入口
├── go.mod                  # Go模块文件
├── internal/               # 内部包
│   ├── config/            # 配置管理
│   ├── database/          # 数据库连接
│   ├── handlers/          # HTTP处理器
│   ├── middleware/        # 中间件
│   ├── models/            # 数据模型
│   ├── services/          # 业务逻辑
│   └── utils/             # 工具函数
├── frontend/               # 前端资源
│   ├── src/               # 源代码
│   │   ├── api/           # API接口
│   │   ├── views/         # 页面组件
│   │   ├── router/        # 路由配置
│   │   ├── stores/        # 状态管理
│   │   └── styles/        # 样式文件
│   ├── package.json       # 前端依赖配置
│   └── vite.config.js     # 构建配置
└── web/                   # 前端构建后资源
    └── dist/              # 构建后的静态文件
```

## 快速开始

### 环境要求

- Go 1.22+
- MySQL 8.0+
- Redis 6+

### 安装步骤

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd ecuams
   ```

2. **安装后端依赖**
   ```bash
   go mod tidy
   ```

3. **安装前端依赖**
   ```bash
   cd frontend
   npm install
   ```

4. **配置数据库**
   ```sql
   -- 创建数据库
   CREATE DATABASE ecuams;
   
   -- 创建用户（可选）
   CREATE USER ecuams_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE ecuams TO ecuams_user;
   ```

5. **配置环境变量**
   ```bash
   export DB_PASSWORD=your_password
   export JWT_SECRET=your-secret-key
   # 其他配置项...
   ```

6. **构建前端**
   ```bash
   cd frontend
   npm run build
   ```

7. **启动应用**
   ```bash
   cd ..
   go run main.go
   ```

8. **访问应用**
   - 登录页面: http://localhost:8080
   - 注册页面: http://localhost:8080/register
   - 仪表板: http://localhost:8080/dashboard

## API文档

### 认证接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/v1/auth/register` | 用户注册 |
| POST | `/api/v1/auth/login` | 用户登录 |
| POST | `/api/v1/auth/logout` | 用户登出 |
| POST | `/api/v1/auth/refresh` | 刷新令牌 |
| GET | `/api/v1/auth/oauth/:provider` | 第三方登录 |
| GET | `/api/v1/auth/oauth/:provider/callback` | 第三方登录回调 |

### 用户接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/users/profile` | 获取用户资料 |
| PUT | `/api/v1/users/profile` | 更新用户资料 |
| POST | `/api/v1/users/change-password` | 修改密码 |

### 角色权限接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/roles/` | 获取角色列表 |
| POST | `/api/v1/roles/` | 创建角色 |
| PUT | `/api/v1/roles/:id` | 更新角色 |
| DELETE | `/api/v1/roles/:id` | 删除角色 |
| POST | `/api/v1/roles/:id/permissions` | 分配权限 |

### 客户端管理接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/clients/` | 获取客户端列表 |
| POST | `/api/v1/clients/` | 创建客户端 |
| PUT | `/api/v1/clients/:id` | 更新客户端 |
| DELETE | `/api/v1/clients/:id` | 删除客户端 |

## 配置说明

### 环境变量

| 变量名 | 默认值 | 描述 |
|--------|--------|------|
| `ENVIRONMENT` | development | 运行环境 |
| `PORT` | 8080 | 服务端口 |
| `DB_HOST` | localhost | 数据库主机 |
| `DB_PORT` | 3306 | 数据库端口 |
| `DB_USER` | root | 数据库用户 |
| `DB_PASSWORD` | password | 数据库密码 |
| `DB_NAME` | ecuams | 数据库名称 |
| `REDIS_HOST` | localhost | Redis主机 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `JWT_SECRET` | your-secret-key | JWT密钥 |
| `JWT_EXPIRE_TIME` | 24 | JWT过期时间（小时） |

### 第三方登录配置

需要在环境变量中配置相应的客户端ID和密钥：

```bash
# GitHub OAuth
export GITHUB_CLIENT_ID=your_github_client_id
export GITHUB_CLIENT_SECRET=your_github_client_secret

# 微信 OAuth
export WECHAT_APP_ID=your_wechat_app_id
export WECHAT_APP_SECRET=your_wechat_app_secret

# QQ OAuth
export QQ_APP_ID=your_qq_app_id
export QQ_APP_SECRET=your_qq_app_secret
```

## 部署说明

### 生产环境部署

1. **编译应用**
   ```bash
   go build -o ecuams main.go
   ```

2. **构建前端**
   ```bash
   cd frontend
   npm run build
   cd ..
   ```

3. **配置生产环境变量**
   ```bash
   export ENVIRONMENT=production
   export JWT_SECRET=your-production-secret
   # 其他生产环境配置...
   ```

4. **使用进程管理器**
   ```bash
   # 使用systemd
   sudo systemctl start ecuams
   
   # 或使用supervisor
   supervisorctl start ecuams
   ```

### Docker部署

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o ecuams main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/ecuams .
COPY --from=builder /app/web ./web
CMD ["./ecuams"]
```

## 安全特性

- 密码使用bcrypt加密
- JWT令牌认证
- 跨域请求保护
- SQL注入防护
- XSS攻击防护
- CSRF保护

## 性能优化

- Redis缓存
- 数据库连接池
- 雪花算法生成ID
- 静态资源压缩
- 响应式设计

## 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 联系方式

如有问题或建议，请通过以下方式联系：

- 提交 Issue
- 发送邮件
- 项目讨论区

---

**注意**: 这是一个演示项目，生产环境使用前请确保：
1. 修改默认密码和密钥
2. 配置HTTPS
3. 设置适当的数据库权限
4. 配置防火墙规则
5. 定期备份数据
.PHONY: gen run build clean

# 生成GORM代码
gen:
	@echo "Generating GORM code..."
	go run ./internal/scripts/gorm_gen.go

# 运行后端服务
run:
	@echo "Running backend service..."
	go run main.go

# 构建后端
build:
	@echo "Building backend..."
	go build -o bin/backend main.go

# 清理生成的文件
clean:
	@echo "Cleaning generated files..."
	rm -rf internal/dal/query/*.go
	rm -f bin/backend

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	go get -u gorm.io/gen/tools/gentool

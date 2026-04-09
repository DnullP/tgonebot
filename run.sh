#!/bin/bash

# TG-OneBot 构建和运行脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查 Go 环境
check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go 未安装，请先安装 Go 1.25+"
        exit 1
    fi
    
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    print_info "检测到 Go 版本: $GO_VERSION"
}

# 检查配置文件
check_config() {
    if [ ! -f "config.json" ]; then
        if [ -f "config.example.json" ]; then
            print_warn "config.json 不存在，从 config.example.json 复制..."
            cp config.example.json config.json
            print_warn "请确认配置后，再通过环境变量 TG_ONEBOT_TELEGRAM_TOKEN 注入 Telegram 凭据"
            exit 1
        else
            print_error "配置文件不存在"
            exit 1
        fi
    fi
}

# 下载依赖
install_deps() {
    print_info "下载依赖..."
    go mod download
    print_info "依赖下载完成"
}

# 运行测试
run_tests() {
    print_info "运行测试..."
    go test ./... -v
    print_info "测试完成"
}

# 构建项目
build() {
    print_info "构建项目..."
    go build -o tg-onebot ./cmd/tg-onebot
    print_info "构建完成: ./tg-onebot"
}

# 运行项目
run() {
    check_config

    if [ -z "$TG_ONEBOT_TELEGRAM_TOKEN" ]; then
        print_error "未设置 TG_ONEBOT_TELEGRAM_TOKEN"
        exit 1
    fi
    
    print_info "启动 TG-OneBot..."
    if [ -n "$1" ]; then
        ./tg-onebot -config "$1"
    else
        ./tg-onebot
    fi
}

# 清理构建产物
clean() {
    print_info "清理构建产物..."
    rm -f tg-onebot
    rm -f coverage.out
    print_info "清理完成"
}

# 显示帮助信息
show_help() {
    cat << EOF
TG-OneBot 构建和运行脚本

用法: $0 [命令] [参数]

命令:
    check       检查环境
    deps        下载依赖
    test        运行测试
    build       构建项目
    run         运行项目 (可选参数: 配置文件路径)
    dev         开发模式 (构建并运行)
    clean       清理构建产物
    help        显示帮助信息

示例:
    $0 check          # 检查环境
    $0 build          # 构建项目
    TG_ONEBOT_TELEGRAM_TOKEN=... $0 run  # 使用默认配置运行
    $0 run config.json # 使用指定配置运行
    $0 dev            # 开发模式

EOF
}

# 主逻辑
main() {
    case "$1" in
        check)
            check_go
            check_config
            ;;
        deps)
            check_go
            install_deps
            ;;
        test)
            check_go
            run_tests
            ;;
        build)
            check_go
            build
            ;;
        run)
            check_go
            run "$2"
            ;;
        dev)
            check_go
            install_deps
            run_tests
            build
            run "$2"
            ;;
        clean)
            clean
            ;;
        help|--help|-h|"")
            show_help
            ;;
        *)
            print_error "未知命令: $1"
            show_help
            exit 1
            ;;
    esac
}

main "$@"

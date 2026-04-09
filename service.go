package tgonebot

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/DnullP/tgonebot/adapter"
	"github.com/DnullP/tgonebot/config"

	"github.com/botuniverse/go-libonebot"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/sirupsen/logrus"
)

const defaultServiceName = "tg-onebot"

var defaultAllowedUpdates = []string{
	models.AllowedUpdateMessage,
	models.AllowedUpdateEditedMessage,
	models.AllowedUpdateChannelPost,
	models.AllowedUpdateEditedChannelPost,
	models.AllowedUpdateMyChatMember,
	models.AllowedUpdateChatMember,
	models.AllowedUpdateCallbackQuery,
}

// Options 定义服务初始化时的运行参数。
type Options struct {
	TelegramToken  string
	Logger         *logrus.Logger
	HTTPClient     *http.Client
	AllowedUpdates []string
	ServiceName    string
}

// Service 封装 Telegram Bot 与 OneBot 桥接服务。
type Service struct {
	logger    *logrus.Logger
	bot       *bot.Bot
	oneBot    *libonebot.OneBot
	adapter   *adapter.TelegramAdapter
	startOnce sync.Once
	closeOnce sync.Once
}

// New 创建一个可复用的 TG-OneBot 服务实例。
func New(cfg config.Config, opts Options) (*Service, error) {
	token := strings.TrimSpace(opts.TelegramToken)
	if token == "" {
		return nil, errors.New("telegram token is required")
	}

	logger := opts.Logger
	if logger == nil {
		logger = logrus.New()
		logger.SetLevel(cfg.GetLogLevel())
		logger.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		var err error
		httpClient, err = NewHTTPClient(cfg.Telegram.Proxy)
		if err != nil {
			return nil, err
		}
	}

	allowedUpdates := opts.AllowedUpdates
	if len(allowedUpdates) == 0 {
		allowedUpdates = DefaultAllowedUpdates()
	} else {
		allowedUpdates = append([]string(nil), allowedUpdates...)
	}

	serviceName := strings.TrimSpace(opts.ServiceName)
	if serviceName == "" {
		serviceName = defaultServiceName
	}

	var tgAdapter *adapter.TelegramAdapter
	handler := func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if tgAdapter == nil {
			logger.Warn("handler invoked before adapter initialization")
			return
		}
		tgAdapter.HandleTelegramMessage(ctx, b, update)
	}

	botOptions := []bot.Option{
		bot.WithHTTPClient(30*time.Second, httpClient),
		bot.WithDefaultHandler(handler),
		bot.WithAllowedUpdates(allowedUpdates),
	}

	tgBot, err := bot.New(token, botOptions...)
	if err != nil {
		return nil, err
	}

	me, err := tgBot.GetMe(context.Background())
	if err != nil {
		return nil, err
	}

	logger.Infof("Bot connected: @%s (%s)", me.Username, me.FirstName)

	self := &libonebot.Self{
		Platform: "telegram",
		UserID:   strconv.FormatInt(me.ID, 10),
	}
	oneBotService := libonebot.NewOneBot(serviceName, self, &cfg.OneBot)
	oneBotService.Logger = logger

	tgAdapter = adapter.NewTelegramAdapter(tgBot, oneBotService, logger)

	return &Service{
		logger:  logger,
		bot:     tgBot,
		oneBot:  oneBotService,
		adapter: tgAdapter,
	}, nil
}

// NewHTTPClient 根据代理配置创建 HTTP 客户端。
func NewHTTPClient(proxy string) (*http.Client, error) {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	if strings.TrimSpace(proxy) != "" {
		proxyURL, err := url.Parse(proxy)
		if err != nil {
			return nil, err
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	return &http.Client{
		Transport: transport,
		Timeout:   60 * time.Second,
	}, nil
}

// DefaultAllowedUpdates 返回默认订阅的 Telegram 更新类型。
func DefaultAllowedUpdates() []string {
	return append([]string(nil), defaultAllowedUpdates...)
}

// Start 启动桥接服务。
func (s *Service) Start() {
	s.startOnce.Do(func() {
		s.adapter.Start()
		go s.oneBot.Run()
		s.logger.Info("TG-OneBot started")
	})
}

// Run 在给定上下文生命周期内运行服务。
func (s *Service) Run(ctx context.Context) error {
	s.Start()
	<-ctx.Done()
	s.Close()
	return nil
}

// Close 停止桥接服务。
func (s *Service) Close() {
	s.closeOnce.Do(func() {
		s.adapter.Stop()
		s.oneBot.Shutdown()
		s.logger.Info("TG-OneBot stopped")
	})
}

// Bot 返回底层 Telegram Bot 实例。
func (s *Service) Bot() *bot.Bot {
	return s.bot
}

// OneBot 返回底层 OneBot 实例。
func (s *Service) OneBot() *libonebot.OneBot {
	return s.oneBot
}

// Logger 返回服务日志实例。
func (s *Service) Logger() *logrus.Logger {
	return s.logger
}

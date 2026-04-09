package adapter

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/botuniverse/go-libonebot"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/sirupsen/logrus"
)

// TelegramAdapter 适配器，桥接 Telegram Bot 和 OneBot
type TelegramAdapter struct {
	bot      *bot.Bot
	oneBot   *libonebot.OneBot
	logger   *logrus.Logger
	ctx      context.Context
	cancelFn context.CancelFunc
}

// NewTelegramAdapter 创建新的适配器
func NewTelegramAdapter(b *bot.Bot, ob *libonebot.OneBot, logger *logrus.Logger) *TelegramAdapter {
	ctx, cancel := context.WithCancel(context.Background())
	return &TelegramAdapter{
		bot:      b,
		oneBot:   ob,
		logger:   logger,
		ctx:      ctx,
		cancelFn: cancel,
	}
}

// Start 启动适配器
func (a *TelegramAdapter) Start() {
	// 注册动作处理器
	mux := libonebot.NewActionMux()

	// 注册消息相关动作
	mux.HandleFunc(libonebot.ActionSendMessage, a.handleSendMessage)
	mux.HandleFunc(libonebot.ActionDeleteMessage, a.handleDeleteMessage)

	// 注册用户相关动作
	mux.HandleFunc(libonebot.ActionGetSelfInfo, a.handleGetSelfInfo)
	mux.HandleFunc(libonebot.ActionGetUserInfo, a.handleGetUserInfo)

	// 注册群组相关动作
	mux.HandleFunc(libonebot.ActionGetGroupInfo, a.handleGetGroupInfo)
	mux.HandleFunc(libonebot.ActionGetGroupMemberInfo, a.handleGetGroupMemberInfo)
	mux.HandleFunc(libonebot.ActionGetGroupMemberList, a.handleGetGroupMemberList)
	mux.HandleFunc(libonebot.ActionLeaveGroup, a.handleLeaveGroup)

	// 注册元动作
	mux.HandleFunc(libonebot.ActionGetStatus, a.handleGetStatus)
	mux.HandleFunc(libonebot.ActionGetVersion, a.handleGetVersion)

	// 注册不支持的可选动作处理器
	mux.HandleFunc(libonebot.ActionGetFriendList, a.handleGetFriendList)
	mux.HandleFunc(libonebot.ActionGetGroupList, a.handleGetGroupList)
	mux.HandleFunc(libonebot.ActionSetGroupName, a.handleSetGroupName)

	a.oneBot.Handle(mux)

	// 推送状态更新事件（符合 OneBot 12 meta.status_update）
	status := a.oneBot.CallAction(libonebot.ActionGetStatus, nil)
	if status.Status == "ok" && status.Data != nil {
		statusUpdate := libonebot.MakeStatusUpdateMetaEvent(
			time.Now(),
			status.Data,
		)
		a.oneBot.Push(&statusUpdate)
		a.logger.Debug("推送状态更新事件")
	}

	// 启动 Telegram Bot 更新监听
	go a.startTelegramUpdates()

	a.logger.Info("TelegramAdapter started")
}

// Stop 停止适配器
func (a *TelegramAdapter) Stop() {
	a.cancelFn()
	a.logger.Info("TelegramAdapter stopped")
}

// startTelegramUpdates 监听 Telegram 更新并转换为 OneBot 事件
func (a *TelegramAdapter) startTelegramUpdates() {
	// 直接启动 Bot，会调用通过 WithDefaultHandler 设置的处理器
	a.bot.Start(a.ctx)
}

// HandleTelegramMessage 对外暴露的默认消息处理入口
func (a *TelegramAdapter) HandleTelegramMessage(ctx context.Context, b *bot.Bot, update *models.Update) {
	a.handleTelegramMessage(ctx, b, update)
}

// handleTelegramMessage 处理 Telegram 消息更新
func (a *TelegramAdapter) handleTelegramMessage(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		a.logger.Debugf("收到非消息更新，类型: %+v", update)
		return
	}

	msg := update.Message

	// 记录消息内容用于调试
	a.logger.Infof("收到来自用户 %d 的消息: ID=%d, Text=%s, ChatType=%s, ChatID=%d",
		msg.From.ID, msg.ID, msg.Text, msg.Chat.Type, msg.Chat.ID)

	// 构造 OneBot 消息
	message := a.convertTelegramMessage(msg)

	// 判断是私聊还是群聊
	var event libonebot.AnyEvent
	if msg.Chat.Type == models.ChatTypePrivate {
		// 私聊消息事件
		a.logger.Infof("处理私聊消息事件：chat_id=%d, user_id=%d, text=%s", msg.Chat.ID, msg.From.ID, msg.Text)
		pe := libonebot.MakePrivateMessageEvent(
			time.Unix(int64(msg.Date), 0),
			strconv.Itoa(msg.ID),
			message,
			msg.Text,
			strconv.FormatInt(msg.From.ID, 10),
		)
		event = &pe
	} else {
		// 群消息事件
		a.logger.Infof("处理群消息事件：chat_type=%s, chat_id=%d, group_id=%d, user_id=%d, text=%s", msg.Chat.Type, msg.Chat.ID, msg.Chat.ID, msg.From.ID, msg.Text)
		ge := libonebot.MakeGroupMessageEvent(
			time.Unix(int64(msg.Date), 0),
			strconv.Itoa(msg.ID),
			message,
			msg.Text,
			strconv.FormatInt(msg.Chat.ID, 10),
			strconv.FormatInt(msg.From.ID, 10),
		)
		event = &ge
	}

	// 推送事件
	a.logger.Debugf("推送事件: %s", event.Name())
	a.oneBot.Push(event)
}

// convertTelegramMessage 将 Telegram 消息转换为 OneBot 消息格式
func (a *TelegramAdapter) convertTelegramMessage(msg *models.Message) libonebot.Message {
	var segments []libonebot.Segment

	// 处理文本
	if msg.Text != "" {
		segments = append(segments, libonebot.TextSegment(msg.Text))
	}

	// 处理图片
	if len(msg.Photo) > 0 {
		// 取最大的图片
		photo := msg.Photo[len(msg.Photo)-1]
		segments = append(segments, libonebot.ImageSegment(photo.FileID))
	}

	// 处理语音
	if msg.Voice != nil {
		segments = append(segments, libonebot.VoiceSegment(msg.Voice.FileID))
	}

	// 处理音频
	if msg.Audio != nil {
		segments = append(segments, libonebot.AudioSegment(msg.Audio.FileID))
	}

	// 处理视频
	if msg.Video != nil {
		segments = append(segments, libonebot.VideoSegment(msg.Video.FileID))
	}

	// 处理文档
	if msg.Document != nil {
		segments = append(segments, libonebot.FileSegment(msg.Document.FileID))
	}

	// 处理位置
	if msg.Location != nil {
		segments = append(segments, libonebot.LocationSegment(
			msg.Location.Latitude,
			msg.Location.Longitude,
			"",
			"",
		))
	}

	// 处理回复
	if msg.ReplyToMessage != nil {
		segments = append([]libonebot.Segment{
			libonebot.ReplySegment(
				strconv.Itoa(msg.ReplyToMessage.ID),
				strconv.FormatInt(msg.ReplyToMessage.From.ID, 10),
			),
		}, segments...)
	}

	return segments
}

// handleSendMessage 处理发送消息动作
func (a *TelegramAdapter) handleSendMessage(w libonebot.ResponseWriter, r *libonebot.Request) {
	pg := libonebot.NewParamGetter(w, r)

	// 获取参数
	detailType, ok := pg.GetString("detail_type")
	if !ok {
		return
	}

	message, ok := pg.GetMessage("message")
	if !ok {
		return
	}

	var chatID int64
	var err error

	if detailType == "private" {
		// 私聊
		userID, ok := pg.GetString("user_id")
		if !ok {
			return
		}
		chatID, err = strconv.ParseInt(userID, 10, 64)
		a.logger.Infof("send_message: 私聊消息，user_id=%s", userID)
	} else if detailType == "group" {
		// 群聊
		groupID, ok := pg.GetString("group_id")
		if !ok {
			return
		}
		chatID, err = strconv.ParseInt(groupID, 10, 64)
		a.logger.Infof("send_message: 群消息，group_id=%s", groupID)
	} else {
		a.logger.Warnf("send_message: 不支持的 detail_type=%s", detailType)
		w.WriteFailed(libonebot.RetCodeBadParam, fmt.Errorf("不支持的 detail_type: %s", detailType))
		return
	}

	if err != nil {
		a.logger.Errorf("send_message: ID 解析失败，error=%v", err)
		w.WriteFailed(libonebot.RetCodeBadParam, fmt.Errorf("无效的 ID: %v", err))
		return
	}

	a.logger.Infof("send_message: 准备发送消息到 chatID=%d", chatID)
	// 发送消息
	result, err := a.sendTelegramMessage(chatID, message)
	if err != nil {
		a.logger.Errorf("send_message: 发送失败，error=%v", err)
		w.WriteFailed(libonebot.RetCodePlatformError, err)
		return
	}

	// 返回结果
	w.WriteData(map[string]interface{}{
		"message_id": strconv.Itoa(result.ID),
		"time":       float64(result.Date),
	})
}

// sendTelegramMessage 发送 Telegram 消息
func (a *TelegramAdapter) sendTelegramMessage(chatID int64, message libonebot.Message) (*models.Message, error) {
	var text string
	var replyToMessageID int64
	var photoFileID string
	var voiceFileID string
	var audioFileID string
	var videoFileID string
	var documentFileID string

	// 解析消息段
	for _, seg := range message {
		switch seg.Type {
		case libonebot.SegTypeText:
			t, _ := seg.Data.GetString("text")
			text += t

		case libonebot.SegTypeReply:
			msgID, _ := seg.Data.GetString("message_id")
			replyToMessageID, _ = strconv.ParseInt(msgID, 10, 64)

		case libonebot.SegTypeImage:
			photoFileID, _ = seg.Data.GetString("file_id")

		case libonebot.SegTypeVoice:
			voiceFileID, _ = seg.Data.GetString("file_id")

		case libonebot.SegTypeAudio:
			audioFileID, _ = seg.Data.GetString("file_id")

		case libonebot.SegTypeVideo:
			videoFileID, _ = seg.Data.GetString("file_id")

		case libonebot.SegTypeFile:
			documentFileID, _ = seg.Data.GetString("file_id")
		}
	}

	// 发送不同类型的消息
	if photoFileID != "" {
		return a.bot.SendPhoto(a.ctx, &bot.SendPhotoParams{
			ChatID:          chatID,
			Photo:           &models.InputFileString{Data: photoFileID},
			Caption:         text,
			ReplyParameters: a.makeReplyParams(replyToMessageID),
		})
	} else if voiceFileID != "" {
		return a.bot.SendVoice(a.ctx, &bot.SendVoiceParams{
			ChatID:          chatID,
			Voice:           &models.InputFileString{Data: voiceFileID},
			Caption:         text,
			ReplyParameters: a.makeReplyParams(replyToMessageID),
		})
	} else if audioFileID != "" {
		return a.bot.SendAudio(a.ctx, &bot.SendAudioParams{
			ChatID:          chatID,
			Audio:           &models.InputFileString{Data: audioFileID},
			Caption:         text,
			ReplyParameters: a.makeReplyParams(replyToMessageID),
		})
	} else if videoFileID != "" {
		return a.bot.SendVideo(a.ctx, &bot.SendVideoParams{
			ChatID:          chatID,
			Video:           &models.InputFileString{Data: videoFileID},
			Caption:         text,
			ReplyParameters: a.makeReplyParams(replyToMessageID),
		})
	} else if documentFileID != "" {
		return a.bot.SendDocument(a.ctx, &bot.SendDocumentParams{
			ChatID:          chatID,
			Document:        &models.InputFileString{Data: documentFileID},
			Caption:         text,
			ReplyParameters: a.makeReplyParams(replyToMessageID),
		})
	} else {
		// 纯文本消息
		return a.bot.SendMessage(a.ctx, &bot.SendMessageParams{
			ChatID:          chatID,
			Text:            text,
			ReplyParameters: a.makeReplyParams(replyToMessageID),
		})
	}
}

// makeReplyParams 构造回复参数
func (a *TelegramAdapter) makeReplyParams(messageID int64) *models.ReplyParameters {
	if messageID == 0 {
		return nil
	}
	return &models.ReplyParameters{
		MessageID: int(messageID),
	}
}

// handleDeleteMessage 处理删除消息动作
func (a *TelegramAdapter) handleDeleteMessage(w libonebot.ResponseWriter, r *libonebot.Request) {
	pg := libonebot.NewParamGetter(w, r)

	messageID, ok := pg.GetString("message_id")
	if !ok {
		return
	}

	msgID, err := strconv.ParseInt(messageID, 10, 64)
	if err != nil {
		w.WriteFailed(libonebot.RetCodeBadParam, fmt.Errorf("无效的 message_id: %v", err))
		return
	}

	// 不支持：Telegram Bot API 在删除消息时需要 chat_id，但 OneBot 标准动作仅提供 message_id
	// 要支持此功能需要在发送消息时缓存 message_id -> chat_id 的映射，或使用扩展字段
	_ = msgID // 避免未使用变量警告
	w.WriteFailed(libonebot.RetCodeUnsupportedAction, fmt.Errorf("delete_message 动作暂不支持：Telegram 删除消息需要 chat_id，但 OneBot 标准仅提供 message_id"))
}

// handleGetSelfInfo 获取机器人自身信息
func (a *TelegramAdapter) handleGetSelfInfo(w libonebot.ResponseWriter, r *libonebot.Request) {
	me, err := a.bot.GetMe(a.ctx)
	if err != nil {
		w.WriteFailed(libonebot.RetCodePlatformError, err)
		return
	}

	w.WriteData(map[string]interface{}{
		"user_id":          strconv.FormatInt(me.ID, 10),
		"user_name":        me.Username,
		"user_displayname": me.FirstName,
	})
}

// handleGetUserInfo 获取用户信息
// 限制：Telegram Bot API 不提供直接获取非群成员用户信息的接口，只能在群组环境中通过 GetChatMember 获取。
// 当前实现无法主动查询任意用户，仅返回骨架响应。
func (a *TelegramAdapter) handleGetUserInfo(w libonebot.ResponseWriter, r *libonebot.Request) {
	pg := libonebot.NewParamGetter(w, r)

	userID, ok := pg.GetString("user_id")
	if !ok {
		return
	}

	a.logger.Warnf("get_user_info: Telegram 不支持直接查询用户信息，仅返回 user_id")
	w.WriteData(map[string]interface{}{
		"user_id":          userID,
		"user_name":        "",
		"user_displayname": "",
	})
}

// handleGetGroupInfo 获取群组信息
func (a *TelegramAdapter) handleGetGroupInfo(w libonebot.ResponseWriter, r *libonebot.Request) {
	pg := libonebot.NewParamGetter(w, r)

	groupID, ok := pg.GetString("group_id")
	if !ok {
		return
	}

	gid, err := strconv.ParseInt(groupID, 10, 64)
	if err != nil {
		w.WriteFailed(libonebot.RetCodeBadParam, fmt.Errorf("无效的 group_id: %v", err))
		return
	}

	chat, err := a.bot.GetChat(a.ctx, &bot.GetChatParams{ChatID: gid})
	if err != nil {
		w.WriteFailed(libonebot.RetCodePlatformError, err)
		return
	}

	w.WriteData(map[string]interface{}{
		"group_id":   strconv.FormatInt(chat.ID, 10),
		"group_name": chat.Title,
	})
}

// handleGetGroupMemberInfo 获取群成员信息
func (a *TelegramAdapter) handleGetGroupMemberInfo(w libonebot.ResponseWriter, r *libonebot.Request) {
	pg := libonebot.NewParamGetter(w, r)

	groupID, ok := pg.GetString("group_id")
	if !ok {
		return
	}

	userID, ok := pg.GetString("user_id")
	if !ok {
		return
	}

	gid, err := strconv.ParseInt(groupID, 10, 64)
	if err != nil {
		w.WriteFailed(libonebot.RetCodeBadParam, fmt.Errorf("无效的 group_id: %v", err))
		return
	}

	uid, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		w.WriteFailed(libonebot.RetCodeBadParam, fmt.Errorf("无效的 user_id: %v", err))
		return
	}

	member, err := a.bot.GetChatMember(a.ctx, &bot.GetChatMemberParams{
		ChatID: gid,
		UserID: uid,
	})
	if err != nil {
		w.WriteFailed(libonebot.RetCodePlatformError, err)
		return
	}

	// 根据成员类型提取用户信息
	var user *models.User
	switch member.Type {
	case models.ChatMemberTypeOwner:
		user = member.Owner.User
	case models.ChatMemberTypeAdministrator:
		user = &member.Administrator.User
	case models.ChatMemberTypeMember:
		user = member.Member.User
	case models.ChatMemberTypeRestricted:
		user = member.Restricted.User
	case models.ChatMemberTypeLeft:
		user = member.Left.User
	case models.ChatMemberTypeBanned:
		user = member.Banned.User
	default:
		w.WriteFailed(libonebot.RetCodePlatformError, fmt.Errorf("未知的成员类型"))
		return
	}

	if user == nil {
		w.WriteFailed(libonebot.RetCodePlatformError, fmt.Errorf("无法获取用户信息"))
		return
	}

	w.WriteData(map[string]interface{}{
		"user_id":          strconv.FormatInt(user.ID, 10),
		"user_name":        user.Username,
		"user_displayname": user.FirstName,
	})
}

// handleGetGroupMemberList 获取群成员列表
// 不支持：Telegram Bot API 未提供批量获取群成员列表的接口。虽然可通过 getChatAdministrators 获取管理员列表（需特定权限），
// 但标准的完整群成员列表无法获取。
func (a *TelegramAdapter) handleGetGroupMemberList(w libonebot.ResponseWriter, r *libonebot.Request) {
	w.WriteFailed(libonebot.RetCodeUnsupportedAction, fmt.Errorf("get_group_member_list 动作暂不支持：Telegram Bot API 不提供批量获取群成员列表的接口"))
}

// handleLeaveGroup 退出群组
func (a *TelegramAdapter) handleLeaveGroup(w libonebot.ResponseWriter, r *libonebot.Request) {
	pg := libonebot.NewParamGetter(w, r)

	groupID, ok := pg.GetString("group_id")
	if !ok {
		return
	}

	gid, err := strconv.ParseInt(groupID, 10, 64)
	if err != nil {
		w.WriteFailed(libonebot.RetCodeBadParam, fmt.Errorf("无效的 group_id: %v", err))
		return
	}

	_, err = a.bot.LeaveChat(a.ctx, &bot.LeaveChatParams{ChatID: gid})
	if err != nil {
		w.WriteFailed(libonebot.RetCodePlatformError, err)
		return
	}

	w.WriteOK()
}

// handleGetStatus 获取状态
// 返回 OneBot 12 标准的状态格式，包含 good 和 bots 列表
func (a *TelegramAdapter) handleGetStatus(w libonebot.ResponseWriter, r *libonebot.Request) {
	// 构造当前机器人的状态信息，符合 OneBot 12 status_update 事件格式
	self := a.oneBot.Self
	bots := []map[string]interface{}{
		{
			"self": map[string]string{
				"platform": self.Platform,
				"user_id":  self.UserID,
			},
			"online": true,
			"good":   true,
		},
	}

	w.WriteData(map[string]interface{}{
		"good": true,
		"bots": bots,
	})
}

// handleGetVersion 获取版本信息
func (a *TelegramAdapter) handleGetVersion(w libonebot.ResponseWriter, r *libonebot.Request) {
	w.WriteData(map[string]interface{}{
		"impl":           "tg-onebot",
		"version":        "1.0.0",
		"onebot_version": "12",
		"platform":       "telegram",
	})
}

// handleGetFriendList 获取好友列表
// 不支持：Telegram 没有"好友"的概念，所有私聊对象都是平等的。Telegram Bot API 无法获取所有与 Bot 有过交互的用户列表。
func (a *TelegramAdapter) handleGetFriendList(w libonebot.ResponseWriter, r *libonebot.Request) {
	w.WriteFailed(libonebot.RetCodeUnsupportedAction, fmt.Errorf("get_friend_list 动作暂不支持：Telegram 无法获取与 Bot 有过交互的所有用户列表"))
}

// handleGetGroupList 获取群列表
// 不支持：Telegram Bot API 不提供直接获取 Bot 所在群组列表的接口。此信息只能通过事件被动获知。
func (a *TelegramAdapter) handleGetGroupList(w libonebot.ResponseWriter, r *libonebot.Request) {
	w.WriteFailed(libonebot.RetCodeUnsupportedAction, fmt.Errorf("get_group_list 动作暂不支持：Telegram Bot API 不提供获取群组列表的接口"))
}

// handleSetGroupName 设置群名称
// 不支持：Telegram Bot 需要管理员权限才能修改群名，且 API 有限制。实际设置群名应通过 Telegram 客户端进行。
func (a *TelegramAdapter) handleSetGroupName(w libonebot.ResponseWriter, r *libonebot.Request) {
	w.WriteFailed(libonebot.RetCodeUnsupportedAction, fmt.Errorf("set_group_name 动作暂不支持：Telegram Bot 权限限制，无法可靠设置群名"))
}

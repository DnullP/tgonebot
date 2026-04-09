package adapter

import (
	"strconv"
	"testing"
	"time"

	"github.com/botuniverse/go-libonebot"
)

func TestMessageSegmentConversion(t *testing.T) {
	t.Run("TextSegment", func(t *testing.T) {
		seg := libonebot.TextSegment("Hello")
		if seg.Type != libonebot.SegTypeText {
			t.Errorf("Expected type 'text', got '%s'", seg.Type)
		}
		text, _ := seg.Data.GetString("text")
		if text != "Hello" {
			t.Errorf("Expected 'Hello', got '%s'", text)
		}
	})

	t.Run("ImageSegment", func(t *testing.T) {
		seg := libonebot.ImageSegment("file123")
		if seg.Type != libonebot.SegTypeImage {
			t.Errorf("Expected type 'image', got '%s'", seg.Type)
		}
		fileID, _ := seg.Data.GetString("file_id")
		if fileID != "file123" {
			t.Errorf("Expected 'file123', got '%s'", fileID)
		}
	})
}

func TestPrivateMessageEvent(t *testing.T) {
	event := libonebot.MakePrivateMessageEvent(
		time.Now(),
		"123",
		libonebot.Message{libonebot.TextSegment("test")},
		"test",
		"456",
	)

	if event.Type != libonebot.EventTypeMessage {
		t.Errorf("Expected type 'message', got '%s'", event.Type)
	}

	if event.DetailType != "private" {
		t.Errorf("Expected detail_type 'private', got '%s'", event.DetailType)
	}

	if event.UserID != "456" {
		t.Errorf("Expected user_id '456', got '%s'", event.UserID)
	}
}

func TestGroupMessageEvent(t *testing.T) {
	event := libonebot.MakeGroupMessageEvent(
		time.Now(),
		"123",
		libonebot.Message{libonebot.TextSegment("test")},
		"test",
		"789",
		"456",
	)

	if event.Type != libonebot.EventTypeMessage {
		t.Errorf("Expected type 'message', got '%s'", event.Type)
	}

	if event.DetailType != "group" {
		t.Errorf("Expected detail_type 'group', got '%s'", event.DetailType)
	}

	if event.GroupID != "789" {
		t.Errorf("Expected group_id '789', got '%s'", event.GroupID)
	}

	if event.UserID != "456" {
		t.Errorf("Expected user_id '456', got '%s'", event.UserID)
	}
}

func TestIDConversion(t *testing.T) {
	t.Run("Int64ToString", func(t *testing.T) {
		id := int64(123456789)
		str := strconv.FormatInt(id, 10)
		if str != "123456789" {
			t.Errorf("Expected '123456789', got '%s'", str)
		}
	})

	t.Run("StringToInt64", func(t *testing.T) {
		str := "123456789"
		id, err := strconv.ParseInt(str, 10, 64)
		if err != nil {
			t.Errorf("Failed to parse: %v", err)
		}
		if id != 123456789 {
			t.Errorf("Expected 123456789, got %d", id)
		}
	})
}

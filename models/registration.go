package models

import (
	"errors"
	"time"

	"example.com/belajar-go/config"
	"gorm.io/gorm"
)

const MaxParticipants = 50

type Registration struct {
	ID        uint      `gorm:"primaryKey"`
	UserId    uint      `gorm:"not null;uniqueIndex:idx_user_event"`
	EventId   uint      `gorm:"not null;uniqueIndex:idx_user_event"`
	CreatedAt time.Time
	User      User      `gorm:"foreignKey:UserId" json:"-"`
	Event     Event     `gorm:"foreignKey:EventId" json:"-"`
}

var(
	ErrEventNotFound 	 = errors.New("Event tidak ditemukan")
	ErrEventPassed 		 = errors.New("Event sudah lewat")
	ErrAlreadyRegistered = errors.New("Sudah terdaftar di event ini")
	ErrEventFull 		 = errors.New("Event sudah penuh")
	ErrNotRegistered 	 = errors.New("Tidak terdaftar di event ini")
)

func RegisterToEvent(userId, eventId uint) error {
	// event harus ada atau sudah dibuat
	var event Event
	err := config.DB.First(&event, eventId).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrEventNotFound
	}
	if err != nil {
		return err
	}

	// 2. event belum lewat
	if event.Datetime.Before(time.Now()) {
		return ErrEventPassed
	}

	// 3. user belum terdaftar
	var count int64
	err = config.DB.Model(&Registration{}).
		Where("user_id = ? AND event_id = ?", userId, eventId).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrAlreadyRegistered
	}

	// 4. kuota belum penuh
	err = config.DB.Model(&Registration{}).
		Where("event_id = ?", eventId).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count >= MaxParticipants {
		return ErrEventFull
	}

	// 5. simpan
	registration := Registration{UserId: userId, EventId: eventId}
	return config.DB.Create(&registration).Error
}

func CancelRegistration(userId, eventId uint) error {
	result := config.DB.
		Where("user_id = ? AND event_id = ?", userId, eventId).
		Delete(&Registration{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotRegistered
	}
	return nil
}
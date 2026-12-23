package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"example.com/belajar-go/models"
	"github.com/gin-gonic/gin"
)

func RegisterEvent(context *gin.Context) {
	eventId, err := strconv.ParseUint(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": "ID event tidak valid",
		})
		return
	}
	userId := context.MustGet("userId").(uint)

	err = models.RegisterToEvent(userId, uint(eventId))
	if err != nil {
		switch {
		case errors.Is(err, models.ErrEventNotFound):
			context.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrEventPassed):
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, models.ErrAlreadyRegistered), errors.Is(err, models.ErrEventFull):
			context.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			context.JSON(http.StatusInternalServerError, gin.H{
				"error": "gagal mendaftar",
			})
		}
		return
	}

	context.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil mendaftar ke event",
	})
}

func CancelEventRegistration(context *gin.Context) {
	eventId, err := strconv.ParseUint(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": "ID event tidak valid",
		})
		return
	}
	userId := context.MustGet("userId").(uint)

	err = models.CancelRegistration(userId, uint(eventId))
	if err != nil {
		if errors.Is(err, models.ErrNotRegistered) {
			context.JSON(http.StatusNotFound, gin.H{
				"error": err.Error()})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "gagal membatalkan pendaftaran",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Pendaftaran dibatalkan",
	})
}
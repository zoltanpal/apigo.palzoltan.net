package handlers

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang-restapi/repositories"
)

var polarizationWord = regexp.MustCompile(`^[\p{L}\p{N}]+(-[\p{L}\p{N}]+)*$`)

// MediaPolarization handles GET /pow/media_polarization.
func MediaPolarization(c *gin.Context) {
	bad := func(message string) { c.JSON(http.StatusBadRequest, gin.H{"error": message}) }
	start, e1 := time.Parse(feedDateLayout, c.Query("start_date"))
	end, e2 := time.Parse(feedDateLayout, c.Query("end_date"))
	if e1 != nil || e2 != nil || end.Before(start) || start.Year() < 1 {
		bad("Use YYYY-MM-DD dates with start_date <= end_date")
		return
	}
	word := strings.TrimSpace(c.Query("word"))
	if !polarizationWord.MatchString(word) {
		bad("word must be a single keyword")
		return
	}
	group := c.DefaultQuery("group_by", "month")
	switch group {
	case "week", "month", "quarter", "year":
	default:
		bad("group_by must be week, month, quarter or year")
		return
	}
	var ids []int64
	for _, csv := range c.QueryArray("sources") {
		for _, part := range strings.Split(csv, ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 32)
			if err != nil || id < 1 {
				bad("sources must contain positive integer IDs")
				return
			}
			ids = append(ids, id)
		}
	}
	report, err := repositories.MediaPolarization(c.Request.Context(), start, end, word, group, ids)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to compute media polarization"})
		return
	}
	c.JSON(http.StatusOK, report)
}

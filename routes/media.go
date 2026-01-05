package routes

import (
	"net/http"
	"shared/fileutils"

	"github.com/gin-gonic/gin"
)

// UploadMedia handles file uploads and returns the SeaweedFS public URL
func UploadMedia(c *gin.Context) {
	companyCode := c.Param("company_code")
	if companyCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company_code is required"})
		return
	}

	_, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	// Define allowed extensions for images
	allowedExts := []string{".jpg", ".jpeg", ".png", ".webp"}

	result, err := fileutils.ProcessAndUploadFile(fileHeader, allowedExts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "File uploaded successfully",
		"public_url": result.PublicURL,
		"fid":        result.Fid,
		"file_name":  result.FileName,
	})
}

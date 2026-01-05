package routes

import (
	"context"
	"net/http"
	"time"

	// "github.com/nandani-y-meizo/visiter-backend/middleware"
	"github.com/nandani-y-meizo/visiter-backend/services"

	"github.com/gin-gonic/gin"
)

// ================== DELETE VISITOR ==================

func DeleteVisitor(c *gin.Context) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Auth check
	// _, err := middleware.GetAccessClaims(c)
	// if err != nil {
	// 	c.AbortWithStatusJSON(http.StatusUnauthorized, err)
	// 	return
	// }

	companyCode := c.Param("company_code")
	id := c.Param("id")

	if companyCode == "" || id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "company_code and id are required",
		})
		return
	}

	service := services.NewVisitorService()
	err := service.Delete(ctx, companyCode, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Visitor deleted successfully",
	})
}


// ================== DELETE PRE-REGISTRATION ==================

func DeletePreRegistration(c *gin.Context) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Auth check
	// _, err := middleware.GetAccessClaims(c)
	// if err != nil {
	// 	c.AbortWithStatusJSON(http.StatusUnauthorized, err)
	// 	return
	// }

	companyCode := c.Param("company_code")
	id := c.Param("id")

	if companyCode == "" || id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "company_code and id are required",
		})
		return
	}

	service := services.NewPreRegistrationService()
	err := service.Delete(ctx, companyCode, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Pre-registration deleted successfully",
	})
}


//location
func DeleteLocation(c *gin.Context) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	companyCode := c.Param("company_code")
	id := c.Param("id")

	if companyCode == "" || id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "company_code and id are required",
		})
		return
	}

	service := services.NewLocationService()
	if err := service.Delete(ctx, companyCode, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Location deleted successfully",
	})
}


// ================== DELETE WALKIN ==================

func DeleteWalkin(c *gin.Context) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	companyCode := c.Param("company_code")
	id := c.Param("id")

	if companyCode == "" || id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "company_code and id are required",
		})
		return
	}

	service := services.NewWalkinService()
	if err := service.Delete(ctx, companyCode, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Walkin deleted successfully",
	})
}

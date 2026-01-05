package routes

import (
	"context"
	"net/http"
	"time"

	// "github.com/nandani-y-meizo/visiter-backend/middleware"
	"github.com/nandani-y-meizo/visiter-backend/requests"
	"github.com/nandani-y-meizo/visiter-backend/services"

	"github.com/gin-gonic/gin"
)

// ================== CREATE VISITOR ==================

func CreateVisitor(c *gin.Context) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Auth check
	// _, err := middleware.GetAccessClaims(c)
	// if err != nil {
	// 	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
	// 		"error": err.Error(),
	// 	})
	// 	return
	// }

	// Get company code
	// companyCode := c.Param("company_code")
	// if companyCode == "" {
	// 	c.JSON(http.StatusBadRequest, gin.H{
	// 		"error": "company_code is required",
	// 	})
	// 	return
	// }


	companyCode := "COMPANY001"

	// Bind request body
	req := requests.NewCreateVisitorRequest()
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Validate request
	if err := req.Validate(c); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Create visitor
	service := services.NewVisitorService()
	visitor, err := service.Create(ctx, companyCode, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, visitor)
}

func CreatePreRegistration(c *gin.Context) {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Auth check (optional – same as visitor)
	// _, err := middleware.GetAccessClaims(c)
	// if err != nil {
	// 	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
	// 		"error": err.Error(),
	// 	})
	// 	return
	// }

	// Get company code
	// companyCode := c.Param("company_code")
	// if companyCode == "" {
	// 	c.JSON(http.StatusBadRequest, gin.H{
	// 		"error": "company_code is required",
	// 	})
	// 	return
	// }

	// TEMP: hardcoded (same as your visitor code)
	companyCode := "COMPANY001"

	// Bind request body
	req := requests.NewCreatePreRegistrationRequest()
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Validate request
	if err := req.Validate(c); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Create pre-registration
	service := services.NewPreRegistrationService()
	preReg, err := service.Create(ctx, companyCode, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, preReg)
}




//=====LOCATION======

func CreateLocation(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	companyCode := "COMPANY001"

	// Bind request body
	req := requests.NewCreateLocationRequest()
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Optional: validate request
	if err := req.Validate(c); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Create location
	service := services.NewLocationService()
	location, err := service.Create(ctx, companyCode, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, location)
}

//walkin
func CreateWalkin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	companyCode := "COMPANY001"

	// Bind request body
	req := requests.NewCreateWalkinRequest()
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Optional: validate request
	if err := req.Validate(c); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Create walkin
	service := services.NewWalkinService()
	walkin, err := service.Create(ctx, companyCode, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, walkin)
}


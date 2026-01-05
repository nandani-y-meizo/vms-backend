package routes

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup) {

	visitor := api.Group("/visiter")
	{
		visitor.POST("/:company_code", CreateVisitor)
		visitor.GET("/:company_code", GetVisitors)
		visitor.POST("/:company_code/get-by-uuids", GetVisitorsByUUIDs)
		visitor.GET("/:company_code/:id", GetVisitorByID)
		visitor.PUT("/:company_code/:id", UpdateVisitor)
		visitor.DELETE("/:company_code/:id", DeleteVisitor)
	}

	preRegistration := api.Group("/pre-registration")
	{
		preRegistration.POST("/:company_code", CreatePreRegistration)
		preRegistration.GET("/:company_code", GetPreRegistrations)
		preRegistration.POST("/:company_code/get-by-uuids", GetPreRegistrationsByUUIDs)
		preRegistration.GET("/:company_code/:id", GetPreRegistrationByID)
		preRegistration.PUT("/:company_code/:id", UpdatePreRegistration)
		preRegistration.DELETE("/:company_code/:id", DeletePreRegistration)
	}

	locations := api.Group("/location")
	{
		locations.POST("/:company_code", CreateLocation)
		locations.GET("/:company_code", GetLocations)
		locations.POST("/:company_code/get-by-uuids", GetLocationsByUUIDs)
		locations.GET("/:company_code/:id", GetLocationByID)
		locations.PUT("/:company_code/:id", UpdateLocation)
		locations.DELETE("/:company_code/:id", DeleteLocation)
	}

	// api.POST("/upload/:company_code", UploadMedia)

	walkins := api.Group("/walkin")
	{
		walkins.POST("/:company_code", CreateWalkin)
		walkins.GET("/:company_code", GetWalkins)
		walkins.POST("/:company_code/get-by-uuids", GetWalkinsByUUIDs)
		walkins.GET("/:company_code/:id", GetWalkinByID)
		walkins.PUT("/:company_code/:id", UpdateWalkin)
		walkins.DELETE("/:company_code/:id", DeleteWalkin)
	}
}

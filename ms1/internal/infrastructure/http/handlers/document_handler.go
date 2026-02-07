package handlers

import (
	"ms1/internal/application/usecases"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DocumentHandler struct {
	createUseCase *usecases.CreateDocumentUseCase
	getUseCase    *usecases.GetDocumentUseCase
	listUseCase   *usecases.ListDocumentsUseCase
	updateUseCase *usecases.UpdateDocumentUseCase
	deleteUseCase *usecases.DeleteDocumentUseCase
	verifyUseCase *usecases.VerifyDocumentUseCase
}

func NewDocumentHandler(
	createUseCase *usecases.CreateDocumentUseCase,
	getUseCase *usecases.GetDocumentUseCase,
	listUseCase *usecases.ListDocumentsUseCase,
	updateUseCase *usecases.UpdateDocumentUseCase,
	deleteUseCase *usecases.DeleteDocumentUseCase,
	verifyUseCase *usecases.VerifyDocumentUseCase,
) *DocumentHandler {
	return &DocumentHandler{
		createUseCase: createUseCase,
		getUseCase:    getUseCase,
		listUseCase:   listUseCase,
		updateUseCase: updateUseCase,
		deleteUseCase: deleteUseCase,
		verifyUseCase: verifyUseCase,
	}
}

type CreateDocumentRequest struct {
	IssuerRUC   string              `json:"issuer_ruc" binding:"required" example:"20123456789"`
	ReceiverRUC string              `json:"receiver_ruc" binding:"required" example:"20987654321"`
	Items       []CreateItemRequest `json:"items" binding:"required,min=1"`
}

type CreateItemRequest struct {
	Description string  `json:"description" binding:"required" example:"Laptop HP"`
	UnitPrice   float64 `json:"unit_price" binding:"required,gt=0" example:"1500.00"`
	Quantity    int     `json:"quantity" binding:"required,gt=0" example:"2"`
}

// Create godoc
// @Summary Crear nuevo documento
// @Description Crea un nuevo documento fiscal con items y calcula automáticamente IGV (18%)
// @Tags documents
// @Accept json
// @Produce json
// @Param document body CreateDocumentRequest true "Datos del documento"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /documents [post]
func (h *DocumentHandler) Create(c *gin.Context) {
	var req CreateDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	items := make([]usecases.CreateItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, usecases.CreateItemInput{
			Description: item.Description,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}
	
	input := usecases.CreateDocumentInput{
		IssuerRUC:   req.IssuerRUC,
		ReceiverRUC: req.ReceiverRUC,
		Items:       items,
	}
	
	doc, err := h.createUseCase.Execute(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, toDocumentResponse(doc))
}

// Get godoc
// @Summary Obtener documento por ID
// @Description Obtiene un documento específico por su ID
// @Tags documents
// @Produce json
// @Param id path string true "Document ID" example:"ABCD-012345678"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /documents/{id} [get]
func (h *DocumentHandler) Get(c *gin.Context) {
	id := c.Param("id")
	
	doc, err := h.getUseCase.Execute(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, toDocumentResponse(doc))
}

// List godoc
// @Summary Listar todos los documentos
// @Description Obtiene la lista completa de documentos
// @Tags documents
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /documents [get]
func (h *DocumentHandler) List(c *gin.Context) {
	docs, err := h.listUseCase.Execute(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	response := make([]interface{}, 0, len(docs))
	for _, doc := range docs {
		response = append(response, toDocumentResponse(doc))
	}
	
	c.JSON(http.StatusOK, response)
}

// Update godoc
// @Summary Actualizar documento
// @Description Actualiza un documento existente
// @Tags documents
// @Accept json
// @Produce json
// @Param id path string true "Document ID" example:"ABCD-012345678"
// @Param document body CreateDocumentRequest true "Datos actualizados"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /documents/{id} [put]
func (h *DocumentHandler) Update(c *gin.Context) {
	id := c.Param("id")
	
	var req CreateDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	items := make([]usecases.CreateItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, usecases.CreateItemInput{
			Description: item.Description,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}
	
	input := usecases.UpdateDocumentInput{
		ID:          id,
		IssuerRUC:   req.IssuerRUC,
		ReceiverRUC: req.ReceiverRUC,
		Items:       items,
	}
	
	doc, err := h.updateUseCase.Execute(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, toDocumentResponse(doc))
}

// Delete godoc
// @Summary Eliminar documento
// @Description Elimina un documento por su ID
// @Tags documents
// @Param id path string true "Document ID" example:"ABCD-012345678"
// @Success 204
// @Failure 500 {object} map[string]interface{}
// @Router /documents/{id} [delete]
func (h *DocumentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	
	if err := h.deleteUseCase.Execute(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusNoContent, nil)
}

// Verify godoc
// @Summary Verificar documento
// @Description Verifica la validez de un documento mediante su firma
// @Tags documents
// @Accept json
// @Produce json
// @Param verification body usecases.VerifyDocumentInput true "Datos de verificación"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /documents/verify [post]
func (h *DocumentHandler) Verify(c *gin.Context) {
	var req usecases.VerifyDocumentInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	isValid, err := h.verifyUseCase.Execute(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"valid": isValid})
}

package controllers

import (
	"crud-app/config"
	"crud-app/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateItem godoc
// @Summary Create a new item
// @Description Add a new item to the database
// @Tags items
// @Accept json
// @Produce json
// @Param item body models.Item true "Item to create"
// @Success 201 {object} models.Item
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /items [post]
func CreateItem(c *gin.Context) {
	var item models.Item

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	query := `INSERT INTO items (name, description, price) VALUES ($1, $2, $3) RETURNING id`
	err := config.DB.QueryRowContext(ctx, query, item.Name, item.Description, item.Price).Scan(&item.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// Read All
func GetItems(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, name, description, price FROM items")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch items"})
		return
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price)
		if err != nil {
			continue
		}
		items = append(items, item)
	}

	c.JSON(http.StatusOK, items)
}

// Read One
func GetItem(c *gin.Context) {
	id := c.Param("id")
	var item models.Item
	err := config.DB.QueryRow("SELECT id, name, description, price FROM items WHERE id=$1", id).
		Scan(&item.ID, &item.Name, &item.Description, &item.Price)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	c.JSON(http.StatusOK, item)
}

// Update
func UpdateItem(c *gin.Context) {
	id := c.Param("id")
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := config.DB.Exec("UPDATE items SET name=$1, description=$2, price=$3 WHERE id=$4",
		item.Name, item.Description, item.Price, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update item"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item updated"})
}

// Delete
func DeleteItem(c *gin.Context) {
	id := c.Param("id")
	result, err := config.DB.Exec("DELETE FROM items WHERE id=$1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete item"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item deleted"})
}

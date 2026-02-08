package main

import (
    "log"

    "github.com/gin-gonic/gin"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

type User struct {
    gorm.Model
    Username string `gorm:"uniqueIndex"`
    Password string
    Token    string
}

type Item struct {
    gorm.Model
    Name  string
    Price float64
}

func main() {
    db, err := gorm.Open(sqlite.Open("shopping.db"), &gorm.Config{})
    if err != nil {
        log.Fatal(err)
    }

    db.AutoMigrate(&User{}, &Item{})

    r := gin.Default()

    r.POST("/users", func(c *gin.Context) {
        var u User
        if err := c.BindJSON(&u); err != nil {
            c.JSON(400, gin.H{"error": "invalid"})
            return
        }
        db.Create(&u)
        c.JSON(200, u)
    })

    r.GET("/users", func(c *gin.Context) {
        var users []User
        db.Find(&users)
        c.JSON(200, users)
    })

    r.POST("/items", func(c *gin.Context) {
        var item Item
        if err := c.BindJSON(&item); err != nil {
            c.JSON(400, gin.H{"error": "invalid"})
            return
        }
        db.Create(&item)
        c.JSON(200, item)
    })

    r.GET("/items", func(c *gin.Context) {
        var items []Item
        db.Find(&items)
        c.JSON(200, items)
    })

    r.Run(":8080")
}

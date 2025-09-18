package people 
import "gorm.io/gorm"


type VIP struct {
	gorm.Model
	Name string `json:"name"`
	Designation string `json:"designation"`
	Rank string `json:"rank"`
}


type VIPInput struct {
    Name        string `json:"name" binding:"required,max=20"`
    Designation string `json:"designation" binding:"required,max=20"`
    Rank        string `json:"rank" binding:"required,max=20"`
}
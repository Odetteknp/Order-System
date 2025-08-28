package entity

import (
   "gorm.io/gorm"
)

type MenuStatus struct {

   gorm.Model

   ID   		   uint    		  	
   Status_Name   	string    		


}
package person

import "fmt"

type Person struct {
	ID   int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name string `json:"name" gorm:"type:char(30);not null"`
	Age  string `json:"age" gorm:"type:char(3);not null"`
	City string `json:"city" gorm:"type:char(20);not null"`
}

func (Person) TableName() string { return "persons" }

func (p *Person) format(provinces map[string]string) {
	if province, ok := provinces[p.City]; ok {
		p.City += " " + province
	}
	p.Name = fmt.Sprintf("%-30.30s", p.Name)
	p.Age = fmt.Sprintf("%-3.3s", p.Age)
	p.City = fmt.Sprintf("%-20.20s", p.City)
}

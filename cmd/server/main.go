package main

//   "context"

// type Product struct {
//   gorm.Model
//   Name string
//   Code  string
//   Price uint
// }

// type User struct {
//   gorm.Model
//   Name     string
//   Email    string
//   Age      uint8
//   Birthday *time.Time
// }

// type People struct {
//   gorm.Model
//   Name string
//   Age  int
//   CreditCard CreditCard
// }

// type CreditCard struct {
//   gorm.Model
//   Number   string
//   PeopleID   uint
// }

// // BeforeSave is a GORM hook that runs before a record is saved (on create or update)
// func (u *User) BeforeSave(tx *gorm.DB) (err error) {
//   fmt.Println("[BeforeSave] user:", u.Name)
//   return nil
// }

// // AfterSave is a GORM hook that runs after a record is saved (on create or update)
// func (u *User) AfterSave(tx *gorm.DB) (err error) {
//   fmt.Println("[AfterSave] user ID:", u.ID)
//    if u.Name == "xhc" {
//         return errors.New("invalid name")
//  }
//   return nil
// }

// func main() {
//   db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
//   if err != nil {
//     panic("failed to connect database")
//   }

// //   ctx := context.Background()

//   // Migrate the schema
//   db.AutoMigrate(&Product{} , &User{} , &People{} , &CreditCard{})

// 	var user User
// 	result := db.First(&user)
// 	fmt.Println("找到的记录数量-> ", result.RowsAffected)
// 	fmt.Println("error-> ", result.Error)

// 	// 打印查询到的用户信息
// 	if result.Error == nil {
// 		fmt.Printf("查询到的用户: ID=%d, Name=%s, Email=%s, Age=%d\n",
// 			user.ID, user.Name, user.Email, user.Age)
// 		if user.Birthday != nil {
// 			fmt.Printf("生日: %s\n", user.Birthday.Format("2006-01-02"))
// 		} else {
// 			fmt.Println("生日: 未设置")
// 		}
// 	}
//   // fmt.Println(user.ID)
// 	// db.Create(&People{
// 	// Name: "jinzhu", Age: 18,
// 	// CreditCard: CreditCard{Number: "411111111111"},
// 	// })

// //   t, err := time.ParseInLocation("2006-01-02", "1990-05-01", time.Local)
// //   if err != nil { /* handle err */ }
// //   user := User{Name: "John2", Email: "1051261635@qq.com" , Age:18 , Birthday:&t}
// //   result := db.Create(&user)
// //   fmt.Println(result.Error)
// //   fmt.Println("印象的行数 ",result.RowsAffected)
// //   fmt.Println(user.ID)

// //   var users = []User{{Name: "xhc"}, {Name: "jinzhu2"}, {Name: "jinzhu3"}}
// //   db.Create(&users)

// //   for _, user := range users {
// // 	fmt.Println("userid ", user.ID)

// //   }

// //   // Create
// //   err = gorm.G[Product](db).Create(ctx, &Product{Code: "D42", Price: 100})

// //   // Read
// //   product, err := gorm.G[Product](db).Where("id = ?", 1).First(ctx) // find product with integer primary key
// //   _, err = gorm.G[Product](db).Where("code = ?", "D42").Find(ctx) // find product with code D42

// //   // Update - update product's price to 200
// //   _, err = gorm.G[Product](db).Where("id = ?", product.ID).Update(ctx, "Price", 200)
//   // Update - update multiple fields
// //   err = gorm.G[Product](db).Where("id = ?", product.ID).Updates(ctx, map[string]interface{}{"Price": 200, "Code": "F42"})

//   // Delete - delete product
// //   err = gorm.G[Product](db).Where("id = ?", product.ID).Delete(ctx)
// }

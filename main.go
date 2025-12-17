package main

import (
	"car-management/driver"
	carHandler "car-management/handler/car"
	engineHandler "car-management/handler/engine"
	carService "car-management/service/car"
	engineService "car-management/service/engine"
	carStore "car-management/store/car"
	engineStore "car-management/store/engine"
	_"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	 router := mux.NewRouter()
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	driver.InitDB()
	defer driver.CloseDB()

	db:= driver.GetDB()
	carStore := carStore.New(db)
	carService := carService.NewCarService(carStore)
	engineStore := engineStore.New(db)
	engineService := engineService.NewEngineServicestore(engineStore)
	carHandler := carHandler.NewCarHandle(carService)
	engineHandler := engineHandler.NewEngineHandler(engineService)

	// schemaFile :="store/schema.sql"
	// if err := executeSchemaFile(db, schemaFile); err!=nil{
	// 	log.Fatal("Error while executing the schema file:", err)
	// }

	router.HandleFunc("/cars/{id}", carHandler.GetCarById).Methods("GET")
	router.HandleFunc("/cars", carHandler.GetCarByBrand).Methods("GET")
	router.HandleFunc("/cars", carHandler.CreateCar).Methods("POST")
	router.HandleFunc("/cars/{id}", carHandler.UpdateCar).Methods("POST")
	router.HandleFunc("/cars/{id}", carHandler.DeleteCar).Methods("DELETE")


	router.HandleFunc("/engin/{id}", engineHandler.GetCarByID).Methods("GET")
	router.HandleFunc("/engin", engineHandler.CreateEngine).Methods("POST")
	router.HandleFunc("/engin/{id}", engineHandler.UpdatedEngine).Methods("PUT")
	router.HandleFunc("/engin/{id}", engineHandler.DeleteEngine).Methods("DELETE")

	port := os.Getenv("PORT")

	if port ==""{
		port = "8080"
	}
	// addr:= fmt.Sprintf("%s", port)
	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Server Listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, router))
	
}

// func executeSchemaFile(db *sql.DB, fileName string) error{
// 	sqlfile, err := os.ReadFile(fileName)
// 	if err!=nil{
// 		return err
// 	}

// 	_, err= db.Exec(string(sqlfile))
// 	if err !=nil{
// 		return  err
// 	}
// 	return nil
// }

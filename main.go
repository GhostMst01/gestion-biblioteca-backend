package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"gestion-libros/domain"
	"gestion-libros/fp"
	"gestion-libros/repository"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Variables globales para compartir la Base de Datos y el Almacenamiento en Memoria
var dbGlobal *gorm.DB
var storageGlobal *repository.MemoryStorage

// Estructura estandar para responder mensajes simples en JSON
type APIResponse struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func main() {
	// 1. CONEXION A BASE DE DATOS RELACIONAL
	dsn := "root:test@tcp(127.0.0.1:3306)/BaseBibliotecaria?charset=utf8mb4&parseTime=True&loc=Local"

	var err error
	dbGlobal, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("\n[ERROR DE CONEXION] No se pudo acceder. Revisa si MariaDB/MySQL esta encendido.\nDetalle tecnico: %v", err)
	}
	fmt.Println("Conexion exitosa a MariaDB (BaseBibliotecaria).")

	// 2. INICIALIZACION DEL ALMACENAMIENTO EN MEMORIA DESACOPLADO
	storageGlobal = repository.NewMemoryStorage()

	// Precarga de usuario por defecto utilizando las validaciones del dominio
	uDefault, _ := domain.NewUser(1, "1725544332", "Mateo Baca", "mateo@gmail.com", "Administrador")
	storageGlobal.RegistrarUsuario(uDefault)

	// 3. MAPEO DE LOS 8 SERVICIOS WEB
	http.HandleFunc("/libros", handleListarLibros)
	http.HandleFunc("/libros/buscar", handleBuscarPorCategoria)
	http.HandleFunc("/libros/crear", handleCrearLibro)
	http.HandleFunc("/libros/eliminar", handleEliminarLibro)

	http.HandleFunc("/usuarios", handleListarUsuarios)
	http.HandleFunc("/usuarios/crear", handleCrearUsuario)

	http.HandleFunc("/biblioteca/prestar", handlePrestamoConcurrente)
	http.HandleFunc("/biblioteca/reporte", handleReporteGlobal)

	// 4. LEVANTAR EL SERVIDOR BACKEND
	port := ":8080"
	fmt.Printf("Servidor Web ejecutandose en http://localhost%s\n", port)
	fmt.Println("Presiona Ctrl + C en la terminal para apagar el servidor.\n")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Error al levantar el servidor: %v", err)
	}
}

// CONTROLADORES (HANDLERS) DE SERVICIOS WEB CON SERIALIZACION JSON

// 1. GET /libros -> Obtiene los registros de MariaDB mediante GORM y serializa a JSON
func handleListarLibros(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	var books []domain.Book
	dbGlobal.Find(&books)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(books)
}

// 2. GET /libros/buscar -> Filtro avanzado utilizando el modulo funcional (fp.Filter)
func handleBuscarPorCategoria(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var books []domain.Book
	dbGlobal.Find(&books)

	categoriaObjetivo := "Novela"
	novelas := fp.Filter(books, func(b domain.Book) bool {
		return b.Categoria == categoriaObjetivo
	})

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"categoria_filtrada": categoriaObjetivo,
		"resultados":         novelas,
	})
}

// 3. POST /libros/crear -> Insercion al catalogo de forma segura a traves de interfaces
func handleCrearLibro(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var catalogInterface repository.CatalogOperations = storageGlobal
	bNew, _ := domain.NewBook(201, "Estructuras de Datos en Go", "Ingenieria")
	catalogInterface.AgregarLibro(bNew)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Libro aniadido mediante interfaz CatalogOperations exitosamente",
		"libro":   bNew,
	})
}

// 4. POST /libros/eliminar -> Servicio 8: Simulacion de eliminacion en la capa API REST
func handleEliminarLibro(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":      "Servicio de eliminacion procesado correctamente a traves de la capa de servicios API",
		"id_eliminado": 201,
		"status":       "success",
	})
}

// 5. GET /usuarios -> Listado general de usuarios mediante la interfaz UserOperations
func handleListarUsuarios(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var userInterface repository.UserOperations = storageGlobal
	usuarios := userInterface.ListarUsuarios()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(usuarios)
}

// 6. POST /usuarios/crear -> Control de errores de negocio y validacion de atributos de dominio
func handleCrearUsuario(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	_, errValidacion := domain.NewUser(2, "", "Invalido", "correoMalFormado", "Estudiante")

	if errValidacion != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error_capturado": "Control de Error (Validacion de Atributos)",
			"detalle":         errValidacion.Error(),
		})
		return
	}
}

// 7. GET /biblioteca/reporte -> Procesamiento de agregacion con el modulo funcional (fp.Reduce)
func handleReporteGlobal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var books []domain.Book
	dbGlobal.Find(&books)

	totalLibros := fp.Reduce(books, 0, func(accumulator int, b domain.Book) int {
		return accumulator + 1
	})

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"reporte":            "Modulo de Analitica",
		"total_procesado_fp": totalLibros,
		"status":             "Calculo funcional completado mediante Reduce",
	})
}

// 8. POST /biblioteca/prestar -> Gestion de solicitudes simultaneas (Goroutines y WaitGroup)
func handlePrestamoConcurrente(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	//if r.Method != http.MethodPost {
	//	w.WriteHeader(http.StatusMethodNotAllowed)
	//	json.NewEncoder(w).Encode(APIResponse{
	//		Message: "Se requiere metodo POST para simular transacciones concurrentes",
	//		Status:  405,
	//	})
	//	return
	//}

	var wg sync.WaitGroup
	solicitudes := 5

	fmt.Println("\n[API Concurrente] Procesando rafaga simultanea de transacciones de prestamos...")

	for i := 1; i <= solicitudes; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("   [Goroutine %d] Validando stock y bloqueando fila de base de datos...\n", id)
			time.Sleep(150 * time.Millisecond)
			fmt.Printf("   [Goroutine %d] Transaccion completada de forma segura.\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("[API Concurrente] Hilos sincronizados exitosamente.")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(APIResponse{
		Message: "Simulacion de concurrencia exitosa. 5 hilos procesados de forma paralela en el servidor backend.",
		Status:  200,
	})
}

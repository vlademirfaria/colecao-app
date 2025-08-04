// backend/main.go
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// Item representa a estrutura de um item da coleção (livro ou gibi)
type Item struct {
	ID               int            `json:"id"`
	Tipo             string         `json:"tipo"`
	TituloPortugues  string         `json:"titulo_portugues"`
	TituloOriginal   sql.NullString `json:"titulo_original"`
	Autor            sql.NullString `json:"autor"`
	Desenhista       sql.NullString `json:"desenhista"` // Pode ser nulo
	ISBN             sql.NullString `json:"isbn"`
	Editora          sql.NullString `json:"editora"`
	Ano              sql.NullInt64  `json:"ano"`
	Idioma           sql.NullString `json:"idioma"`
	Edicao           sql.NullString `json:"edicao"`
}

var db *sql.DB

// connectDB conecta-se à base de dados MySQL
func connectDB() {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4", user, password, host, port, dbname)
	
	var err error
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("mysql", dsn)
		if err != nil {
			log.Fatalf("Falha ao abrir conexão com a base de dados: %v", err)
		}
		err = db.Ping()
		if err == nil {
			fmt.Println("Conexão com a base de dados MySQL estabelecida com sucesso!")
			return
		}
		log.Printf("Falha ao conectar com a base de dados (tentativa %d/%d): %v", i+1, maxRetries, err)
		time.Sleep(5 * time.Second)
	}
	log.Fatal("Não foi possível conectar à base de dados após várias tentativas. Desistindo.")
}

func setJSONHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
}

func itemsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
        w.WriteHeader(http.StatusOK)
        return
    }
	switch r.Method {
	case "GET":
		getItems(w, r)
	case "POST":
		createItem(w, r)
	default:
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
	}
}

func itemHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
    if r.Method == "OPTIONS" {
        w.WriteHeader(http.StatusOK)
        return
    }
	idStr := strings.TrimPrefix(r.URL.Path, "/api/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case "PUT":
		updateItem(w, r, id)
	case "DELETE":
		deleteItem(w, r, id)
	default:
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
	}
}

// ATUALIZADO: getItems agora constrói a query dinamicamente com base em múltiplos filtros
func getItems(w http.ResponseWriter, r *http.Request) {
	// Query base
	query := "SELECT id, tipo, titulo_portugues, titulo_original, autor, desenhista, isbn, editora, ano, idioma, edicao FROM itens"
	
	// Slice para as condições WHERE e para os argumentos da query
	conditions := []string{}
	args := []interface{}{}

	// Pega os parâmetros da URL
	filters := r.URL.Query()

    // Mapeia os filtros da URL para as colunas do banco
    filterMap := map[string]string{
        "titulo_portugues": "titulo_portugues",
        "titulo_original":  "titulo_original",
        "autor":            "autor",
        "editora":          "editora",
        "isbn":             "isbn",
        "ano":              "ano",
        "idioma":           "idioma",
        "edicao":           "edicao",
    }
    
    for param, column := range filterMap {
        if value := filters.Get(param); value != "" {
            // Para o ano, usamos comparação exata. Para os outros, usamos LIKE para busca parcial.
            if param == "ano" {
                conditions = append(conditions, fmt.Sprintf("`%s` = ?", column))
                args = append(args, value)
            } else {
                conditions = append(conditions, fmt.Sprintf("`%s` LIKE ?", column))
                args = append(args, "%"+value+"%")
            }
        }
    }

	// Se houver condições, anexa à query
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Adiciona ordenação
	query += " ORDER BY titulo_portugues"

	// Executa a query com os argumentos
	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := []Item{}
	for rows.Next() {
		var i Item
		err := rows.Scan(&i.ID, &i.Tipo, &i.TituloPortugues, &i.TituloOriginal, &i.Autor, &i.Desenhista, &i.ISBN, &i.Editora, &i.Ano, &i.Idioma, &i.Edicao)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		items = append(items, i)
	}

	setJSONHeader(w)
	json.NewEncoder(w).Encode(items)
}

func createItem(w http.ResponseWriter, r *http.Request) {
	var i Item
	if err := json.NewDecoder(r.Body).Decode(&i); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	query := `INSERT INTO itens (tipo, titulo_portugues, titulo_original, autor, desenhista, isbn, editora, ano, idioma, edicao) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := db.Exec(query, i.Tipo, i.TituloPortugues, i.TituloOriginal, i.Autor, i.Desenhista, i.ISBN, i.Editora, i.Ano, i.Idioma, i.Edicao)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, err := result.LastInsertId()
    if err != nil {
        http.Error(w, "Erro ao obter o ID do item inserido", http.StatusInternalServerError)
        return
    }
    i.ID = int(id)
	setJSONHeader(w)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(i)
}

func updateItem(w http.ResponseWriter, r *http.Request, id int) {
	var i Item
	if err := json.NewDecoder(r.Body).Decode(&i); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	query := `UPDATE itens SET tipo=?, titulo_portugues=?, titulo_original=?, autor=?, desenhista=?, isbn=?, editora=?, ano=?, idioma=?, edicao=? WHERE id=?`
	_, err := db.Exec(query, i.Tipo, i.TituloPortugues, i.TituloOriginal, i.Autor, i.Desenhista, i.ISBN, i.Editora, i.Ano, i.Idioma, i.Edicao, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	setJSONHeader(w)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(i)
}

func deleteItem(w http.ResponseWriter, r *http.Request, id int) {
	query := `DELETE FROM itens WHERE id=?`
	_, err := db.Exec(query, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	connectDB()
	defer db.Close()
    fs := http.FileServer(http.Dir("./frontend"))
    http.Handle("/", fs)
	http.HandleFunc("/api/items", itemsHandler)
	http.HandleFunc("/api/items/", itemHandler)
	log.Println("Servidor iniciado na porta 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

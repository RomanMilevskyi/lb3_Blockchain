package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// RegistryRecord — модель запису цифрового реєстру студентів [cite: 118, 133]
type RegistryRecord struct {
	RecordID  string `json:"record_id"` // Унікальний ідентифікатор [cite: 135]
	FullName  string `json:"full_name"` // ПІБ студента [cite: 136]
	Data      string `json:"data"`      // Додаткові дані (група, курс) [cite: 137]
	Timestamp int64  `json:"timestamp"` // Часова мітка створення [cite: 138]
}

// BlockMilevskyi — структура блоку, що містить записи реєстру [cite: 115]
type BlockMilevskyi struct {
	Index        int              `json:"index"`
	Timestamp    int64            `json:"timestamp"`
	Records      []RegistryRecord `json:"records"` // Список підтверджених записів [cite: 103]
	Proof        int              `json:"proof"`
	PreviousHash string           `json:"previous_hash"`
	Hash         string           `json:"hash"`
}

// BlockchainMilevskyi — керує ланцюгом та чергою нових записів [cite: 119]
type BlockchainMilevskyi struct {
	Chain   []BlockMilevskyi `json:"chain"`
	Mempool []RegistryRecord `json:"mempool"` // Тимчасове сховище записів [cite: 114, 119]
}

// CalculateHashMilevskyi обчислює унікальний хеш блоку [cite: 120]
func CalculateHashMilevskyi(block BlockMilevskyi) string {
	record := strconv.Itoa(block.Index) + block.PreviousHash + strconv.Itoa(block.Proof)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// NewBlockchainMilevskyi створює реєстр з Генезис-блоком [cite: 111]
func NewBlockchainMilevskyi() *BlockchainMilevskyi {
	bc := &BlockchainMilevskyi{
		Chain:   []BlockMilevskyi{},
		Mempool: []RegistryRecord{},
	}
	genesis := BlockMilevskyi{
		Index:        0,
		Timestamp:    time.Now().Unix(),
		Records:      []RegistryRecord{},
		Proof:        8062006, // Твій Nonce (день народження)
		PreviousHash: "Milevskyi",
	}
	genesis.Hash = CalculateHashMilevskyi(genesis)
	bc.Chain = append(bc.Chain, genesis)
	return bc
}

// --- API ОБРОБНИКИ (API Handlers) ---

// POST /registry/record — додає новий запис у Mempool [cite: 119, 143]
func (bc *BlockchainMilevskyi) addRecord(c *gin.Context) {
	var record RegistryRecord
	if err := c.ShouldBindJSON(&record); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid JSON data"})
		return
	}
	record.Timestamp = time.Now().Unix()
	bc.Mempool = append(bc.Mempool, record) // Додавання в чергу [cite: 119]
	c.JSON(http.StatusCreated, gin.H{"status": "success", "message": "Record added to Mempool"})
}

// GET /registry/records — виводить усі записи з усіх блоків [cite: 122, 144]
func (bc *BlockchainMilevskyi) getAllRecords(c *gin.Context) {
	var allRecords []RegistryRecord
	for _, block := range bc.Chain {
		allRecords = append(allRecords, block.Records...) // Витягування транзакцій 
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "records": allRecords})
}

// GET /registry/verify/:id — перевіряє існування запису за RecordID [cite: 122, 145]
func (bc *BlockchainMilevskyi) verifyRecord(c *gin.Context) {
	id := c.Param("id")
	for _, block := range bc.Chain {
		for _, rec := range block.Records {
			if rec.RecordID == id { // Пошук за унікальним ключем [cite: 153]
				c.JSON(http.StatusOK, gin.H{"found": true, "record": rec})
				return
			}
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"found": false, "message": "Record ID not found in blockchain"})
}

// GET /mine — підтверджує записи та очищує Mempool [cite: 120, 147]
func (bc *BlockchainMilevskyi) mine(c *gin.Context) {
	if len(bc.Mempool) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "No records in Mempool to mine"})
		return
	}
	prevBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := BlockMilevskyi{
		Index:        len(bc.Chain),
		Timestamp:    time.Now().Unix(),
		Records:      bc.Mempool, // Включення записів у блок [cite: 120]
		PreviousHash: prevBlock.Hash,
		Proof:        100,
	}
	newBlock.Hash = CalculateHashMilevskyi(newBlock)
	bc.Chain = append(bc.Chain, newBlock)
	bc.Mempool = []RegistryRecord{} // Очищення Mempool після успіху [cite: 121]
	c.JSON(http.StatusOK, gin.H{"status": "success", "block": newBlock})
}

func main() {
	bc := NewBlockchainMilevskyi()
	r := gin.Default()

	// Налаштування маршрутів реєстру [cite: 142]
	r.POST("/registry/record", bc.addRecord)       // Додати запис [cite: 143]
	r.GET("/registry/records", bc.getAllRecords)   // Отримати всі записи [cite: 144]
	r.GET("/registry/verify/:id", bc.verifyRecord) // Перевірка за ID [cite: 145]
	r.GET("/mine", bc.mine)                        // Майнінг [cite: 147]

	fmt.Println("=== Digital Registry Milevskyi (Lab 3) is running on port 8080 ===")
	r.Run(":8080") // Запуск сервера [cite: 180]
}
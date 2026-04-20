package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// RegistryRecord описує запис у цифровому реєстрі (напр. студент) [cite: 134]
type RegistryRecord struct {
	RecordID  string `json:"record_id"` // Унікальний ID [cite: 135]
	FullName  string `json:"full_name"` // ПІБ [cite: 136]
	Data      string `json:"data"`      // Інформація (група, курс) [cite: 137]
	Timestamp int64  `json:"timestamp"` // Мітка часу [cite: 138]
}

// BlockMilevskyi містить записи реєстру [cite: 115]
type BlockMilevskyi struct {
	Index        int              `json:"index"`
	Timestamp    int64            `json:"timestamp"`
	Records      []RegistryRecord `json:"records"`
	Proof        int              `json:"proof"`
	PreviousHash string           `json:"previous_hash"`
	Hash         string           `json:"hash"`
}

type BlockchainMilevskyi struct {
	Chain   []BlockMilevskyi `json:"chain"`
	Mempool []RegistryRecord `json:"mempool"` // Тимчасове сховище [cite: 114, 119]
}

// CalculateHashMilevskyi генерує хеш для блоку [cite: 109]
func CalculateHashMilevskyi(block BlockMilevskyi) string {
	record := strconv.Itoa(block.Index) + block.PreviousHash + strconv.Itoa(block.Proof)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// NewBlockchainMilevskyi ініціалізує реєстр [cite: 117]
func NewBlockchainMilevskyi() *BlockchainMilevskyi {
	bc := &BlockchainMilevskyi{
		Chain:   []BlockMilevskyi{},
		Mempool: []RegistryRecord{},
	}
	genesis := BlockMilevskyi{
		Index:        0,
		Timestamp:    time.Now().Unix(),
		Records:      []RegistryRecord{},
		Proof:        8062006, // Твій день народження [Milevskyi context]
		PreviousHash: "Milevskyi",
	}
	genesis.Hash = CalculateHashMilevskyi(genesis)
	bc.Chain = append(bc.Chain, genesis)
	return bc
}

// API Handlers

// POST /registry/record - додавання в Mempool [cite: 143]
func (bc *BlockchainMilevskyi) addRecord(c *gin.Context) {
	var record RegistryRecord
	if err := c.ShouldBindJSON(&record); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}
	record.Timestamp = time.Now().Unix()
	bc.Mempool = append(bc.Mempool, record) // Додаємо в чергу [cite: 119]
	c.JSON(http.StatusCreated, gin.H{"status": "Success", "message": "Record added to Mempool"})
}

// GET /registry/records - всі записи з усіх блоків [cite: 144]
func (bc *BlockchainMilevskyi) getAllRecords(c *gin.Context) {
	var allRecords []RegistryRecord
	for _, block := range bc.Chain {
		allRecords = append(allRecords, block.Records...) // Витягуємо дані з блоків [cite: 122]
	}
	c.JSON(http.StatusOK, gin.H{"records": allRecords})
}

// GET /registry/verify/:id - пошук за ID [cite: 145]
func (bc *BlockchainMilevskyi) verifyRecord(c *gin.Context) {
	id := c.Param("id")
	for _, block := range bc.Chain {
		for _, rec := range block.Records {
			if rec.RecordID == id { // Перевірка існування за ID [cite: 104]
				c.JSON(http.StatusOK, gin.H{"found": true, "record": rec})
				return
			}
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"found": false, "message": "Record not found"})
}

// GET /mine - створення блоку [cite: 147]
func (bc *BlockchainMilevskyi) mine(c *gin.Context) {
	if len(bc.Mempool) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mempool is empty"})
		return
	}
	prevBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := BlockMilevskyi{
		Index:        len(bc.Chain),
		Timestamp:    time.Now().Unix(),
		Records:      bc.Mempool, // Включаємо записи в блок [cite: 120]
		PreviousHash: prevBlock.Hash,
		Proof:        100, // Спрощений PoW
	}
	newBlock.Hash = CalculateHashMilevskyi(newBlock)
	bc.Chain = append(bc.Chain, newBlock)
	bc.Mempool = []RegistryRecord{} // Очищення Mempool [cite: 121]
	c.JSON(http.StatusOK, newBlock)
}

func main() {
	bc := NewBlockchainMilevskyi()
	r := gin.Default()

	r.POST("/registry/record", bc.addRecord)     // Створити запис [cite: 143]
	r.GET("/registry/records", bc.getAllRecords) // Всі записи [cite: 144]
	r.GET("/registry/verify/:id", bc.verifyRecord) // Пошук [cite: 145]
	r.GET("/mine", bc.mine)                      // Підтвердити [cite: 147]

	fmt.Println("Digital Registry Milevskyi running on port 8080...")
	r.Run(":8080")
}
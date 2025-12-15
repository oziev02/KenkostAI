package usecase

import (
	"crypto/rand"
	"encoding/hex"
)

// TechnicalCodeGenerator интерфейс для генерации технических кодов
type TechnicalCodeGenerator interface {
	Generate() string
}

// technicalCodeGeneratorImpl реализация генератора технических кодов
type technicalCodeGeneratorImpl struct{}

// NewTechnicalCodeGenerator создает новый генератор кодов
func NewTechnicalCodeGenerator() TechnicalCodeGenerator {
	return &technicalCodeGeneratorImpl{}
}

// Generate генерирует уникальный технический код
func (g *technicalCodeGeneratorImpl) Generate() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return "TC_" + hex.EncodeToString(bytes)
}


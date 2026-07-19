package models

import (
	"github.com/google/uuid"
	"time"
)

type FaqNode struct {
	Id           uuid.UUID
	ParentId     *uuid.UUID
	MessageAr    *string
	MessageEn    *string
	Answer       *string
	DisplayOrder int32
	Vertical     Vertical
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

type Vertical int

const (
	Unknown Vertical = iota
	HalanCredit
	HalanSalaryLending
	HalanPay
	HalanCommerce
	HalanCashIt
	HalanAutoLoans
	HalanGames
	Halan
	HalanMF
	HalanCard
	HalanInvestment
	HalanGameiya
	SecuredLoans
)

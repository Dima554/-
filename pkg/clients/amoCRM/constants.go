package amoCRM

// Fallback status IDs (used when pipeline statuses haven't been loaded yet)
const (
	AmoStatusNew      = 60836270 // Новый лид
	AmoStatusLinkSent = 60836274 // Ссылка на оплату отправлена
	AmoStatusWaiting  = 60836278 // Ожидание оплаты
	AmoStatusFollowUp = 60836282 // Дожим / Реанимация
	AmoStatusPaid     = 60836286 // Оплатил
	AmoStatusLost     = 60836290 // Потерян

	AmoStatusClosingInvoiceNew = 0 // fallback; real ID loaded from pipeline
)

// Pipeline status names — match the reference implementation exactly
const (
	PrepayPipeline  = "ожидание предоплаты"
	ClosePipeline   = "закрытие счета"
	SuccessPipeline = "успешно реализовано"
)

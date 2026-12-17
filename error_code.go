package celcoin

// errorCodeOrEmpty código de erro da resposta da Celcoin; vazio quando a resposta não traz o código (o erro cai
// no mapeamento genérico em vez de causar pânico por ponteiro nulo).
func errorCodeOrEmpty(e *ErrorDefault) string {
	if e == nil || e.ErrorCode == nil {
		return ""
	}
	return *e.ErrorCode
}

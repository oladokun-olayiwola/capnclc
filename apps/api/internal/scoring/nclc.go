package scoring

import "github.com/oladokun-olayiwola/capnclc/apps/api/internal/domain"

type NCLCResult struct {
	RawScore      int  `json:"raw_score"`
	NCLCLevel     int  `json:"nclc_level"`
	MeetsNCLC7    bool `json:"meets_nclc7"`
	NextThreshold int  `json:"next_threshold"`
}

// ConvertToNCLC maps raw exam scores to NCLC bands (4 to 10).
func ConvertToNCLC(exam domain.ExamType, module domain.ModuleType, raw int) NCLCResult {
	level := 0
	next := 0

	switch exam {
	case domain.ExamTCF:
		level, next = mapTCF(module, raw)
	case domain.ExamTEF:
		level, next = mapTEF(module, raw)
	}

	return NCLCResult{
		RawScore:      raw,
		NCLCLevel:     level,
		MeetsNCLC7:    level >= 7,
		NextThreshold: next,
	}
}

func mapTCF(module domain.ModuleType, raw int) (int, int) {
	switch module {
	case domain.ModuleListening: // Scale: 100 - 699
		switch {
		case raw >= 549:
			return 10, 699
		case raw >= 523:
			return 9, 549
		case raw >= 503:
			return 8, 523
		case raw >= 458:
			return 7, 503
		case raw >= 398:
			return 6, 458
		case raw >= 369:
			return 5, 398
		case raw >= 331:
			return 4, 369
		default:
			return 3, 331
		}
	case domain.ModuleReading: // Scale: 100 - 699
		switch {
		case raw >= 549:
			return 10, 699
		case raw >= 524:
			return 9, 549
		case raw >= 499:
			return 8, 524
		case raw >= 453:
			return 7, 499
		case raw >= 406:
			return 6, 453
		case raw >= 375:
			return 5, 406
		case raw >= 342:
			return 4, 375
		default:
			return 3, 342
		}
	case domain.ModuleWriting, domain.ModuleSpeaking: // Scale: 0 - 20
		switch {
		case raw >= 16:
			return 10, 20
		case raw >= 14:
			return 9, 16
		case raw >= 12:
			return 8, 14
		case raw >= 10:
			return 7, 12
		case raw >= 7:
			return 6, 10
		case raw >= 6:
			return 5, 7
		case raw >= 4:
			return 4, 6
		default:
			return 3, 4
		}
	}
	return 0, 0
}

func mapTEF(module domain.ModuleType, raw int) (int, int) {
	// TEF Canada Equivalence Scale (Listening /360, Reading /300, Writing & Speaking /450)
	switch module {
	case domain.ModuleListening:
		switch {
		case raw >= 316:
			return 10, 360
		case raw >= 298:
			return 9, 316
		case raw >= 280:
			return 8, 298
		case raw >= 249:
			return 7, 280
		case raw >= 217:
			return 6, 249
		case raw >= 181:
			return 5, 217
		case raw >= 145:
			return 4, 181
		default:
			return 3, 145
		}
	case domain.ModuleReading:
		switch {
		case raw >= 263:
			return 10, 300
		case raw >= 248:
			return 9, 263
		case raw >= 233:
			return 8, 248
		case raw >= 207:
			return 7, 233
		case raw >= 181:
			return 6, 207
		case raw >= 151:
			return 5, 181
		case raw >= 121:
			return 4, 151
		default:
			return 3, 121
		}
	case domain.ModuleWriting, domain.ModuleSpeaking:
		switch {
		case raw >= 393:
			return 10, 450
		case raw >= 371:
			return 9, 393
		case raw >= 349:
			return 8, 371
		case raw >= 310:
			return 7, 349
		case raw >= 271:
			return 6, 310
		case raw >= 226:
			return 5, 271
		case raw >= 181:
			return 4, 226
		default:
			return 3, 181
		}
	}
	return 0, 0
}

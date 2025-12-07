package prices

import (
	"fmt"

	"github.com/geocoder89/practice-calculator/conversion"
	"github.com/geocoder89/practice-calculator/file-manager"
)

type TaxIncludedPriceJob struct {
	IOManager *filemanager.FileManager `json:"-"`
	TaxRate           float64 `json:"tax_rate"`
	InputPrices       []float64 `json:"input_prices"`
	TaxIncludedPrices map[string]string `json:"tax_included_prices"`
}

func (job *TaxIncludedPriceJob) loadData() {
	
	lines, err := job.IOManager.Readlines()


	if err != nil {
		fmt.Println(err)
		return
	}
	prices,err := conversion.StringsToFloats(lines)


	if err != nil {
		fmt.Println(err)
		return
	}

	job.InputPrices = prices

}

func (job *TaxIncludedPriceJob) Process(doneChan chan bool) {
	job.loadData()
	result := make(map[string]string)

	for _, price := range job.InputPrices {
		taxIncludedPrice := price * (1 + job.TaxRate)
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%.2f", taxIncludedPrice)
	}

	job.TaxIncludedPrices = result

	job.IOManager.WriteResult(job)

	doneChan <- true

}
func NewTaxIncludedPriceJob(fm *filemanager.FileManager,taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		IOManager: fm,
		InputPrices: []float64{10, 20, 30},
		TaxRate:     taxRate,
		
	}
}

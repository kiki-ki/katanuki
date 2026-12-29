// Package column names the columns of UniDic that katanuki reads.
package column

const (
	POS = iota
	Sub
	Detail
	Type
	Form
	Lemma
	Base
	Count
)

var inUniDic = [Count]int{POS: 0, Sub: 1, Detail: 2, Type: 4, Form: 5, Lemma: 7, Base: 10}

const Last = 10

func Select(all []string) []string {
	kept := make([]string, Count)
	for to, from := range inUniDic {
		kept[to] = all[from]
	}
	return kept
}

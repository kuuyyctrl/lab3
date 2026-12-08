package utils

func PageFormat(page_num, page_size int32) (pn, ps int32) {

	pn = page_num
	ps = page_size
	if pn < 1 {
		pn = 1
	}
	if ps < 1 || ps > 20 {
		ps = 20
	}
	return pn, ps
}

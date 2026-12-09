package repository

func normalizedPage(p, pageSize int) (page, size int) {
	page = max(p, 1)
	size = min(max(pageSize, 1), 100)

	if pageSize <= 0 {
		size = 10
	}

	return page, size
}

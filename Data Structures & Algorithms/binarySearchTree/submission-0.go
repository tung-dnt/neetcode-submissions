type TreeMap struct {
	keys   []int
	values map[int]int
}

func NewTreeMap() *TreeMap {
	return &TreeMap{
		keys:   []int{},
		values: make(map[int]int),
	}
}

func (tm *TreeMap) Insert(key, val int) {
	if _, exists := tm.values[key]; exists {
		tm.values[key] = val
		return
	}

	idx := tm.searchInsertIdx(key)
	tm.keys = append(tm.keys, 0)
	copy(tm.keys[idx+1:], tm.keys[idx:])
	tm.keys[idx] = key
	tm.values[key] = val
}

func (tm *TreeMap) Get(key int) int {
	val, ok := tm.values[key]
	if !ok {
		return -1
	}
	return val
}

func (tm *TreeMap) GetMin() int {
	if len(tm.keys) == 0 {
		return -1
	}
	return tm.values[tm.keys[0]]
}

func (tm *TreeMap) GetMax() int {
	if len(tm.keys) == 0 {
		return -1
	}
	return tm.values[tm.keys[len(tm.keys)-1]]
}

func (tm *TreeMap) Remove(key int) {
	if _, exists := tm.values[key]; !exists {
		return
	}

	idx := tm.binSearch(key)
	if idx != -1 {
		tm.keys = append(tm.keys[:idx], tm.keys[idx+1:]...)
	}
	delete(tm.values, key)
}

func (tm *TreeMap) GetInorderKeys() []int {
	return append([]int(nil), tm.keys...)
}

func (tm *TreeMap) binSearch(target int) int {
	l, r := 0, len(tm.keys)-1
	for l <= r {
		mid := l + (r-l)/2
		if tm.keys[mid] < target {
			l = mid + 1
		} else if tm.keys[mid] > target {
			r = mid - 1
		} else {
			return mid
		}
	}
	return -1
}

func (tm *TreeMap) searchInsertIdx(target int) int {
	l, r := 0, len(tm.keys)
	for l < r {
		mid := l + (r-l)/2
		if tm.keys[mid] < target {
			l = mid + 1
		} else {
			r = mid
		}
	}
	return l
}
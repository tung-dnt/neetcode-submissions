import "slices"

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

	idx, _ := slices.BinarySearch(tm.keys, key)
	tm.keys = slices.Insert(tm.keys, idx, key)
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

	idx, found := slices.BinarySearch(tm.keys, key)
	if found {
		tm.keys = slices.Delete(tm.keys, idx, idx+1)
	}
	delete(tm.values, key)
}

func (tm *TreeMap) GetInorderKeys() []int {
	return slices.Clone(tm.keys)
}
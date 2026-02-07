package main

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type node struct {
	key   int
	value int
	left  *node
	right *node
}

type OrderedMap struct {
	root *node
	size int
}

func NewOrderedMap() OrderedMap {
	return OrderedMap{}
}

func (m *OrderedMap) Insert(key, value int) {
	m.root = m.insertR(m.root, key, value)

}

func (m *OrderedMap) insertR(nd *node, key, value int) *node {
	if nd == nil {
		m.size++
		return &node{
			key:   key,
			value: value,
			left:  nil,
			right: nil,
		}
	}

	if key < nd.key {
		nd.left = m.insertR(nd.left, key, value)
	} else if key > nd.key {
		nd.right = m.insertR(nd.right, key, value)
	} else {
		nd.value = value
	}

	return nd
}

func (m *OrderedMap) Erase(key int) {

	m.root = m.eraseRecurse(m.root, key)

}

func (m *OrderedMap) eraseRecurse(nd *node, key int) *node {
	if nd == nil {
		return nil
	}

	if key < nd.key {
		nd.left = m.eraseRecurse(nd.left, key)
	} else if key > nd.key {
		nd.right = m.eraseRecurse(nd.right, key)
	} else {
		m.size--

		if nd.left == nil && nd.right == nil {
			return nil
		}

		if nd.left == nil {
			return nd.right
		}
		if nd.right == nil {
			return nd.left
		}

		minNd := m.findMin(nd.right)
		nd.key = minNd.key
		nd.value = minNd.value
		nd.right = m.eraseRecurse(nd.right, minNd.key)
		return nd
	}

	return nd
}

func (m *OrderedMap) findMin(nd *node) *node {
	if nd == nil {
		return nil
	}

	for nd.left != nil {
		nd = nd.left
	}

	return nd
}

func (m *OrderedMap) Contains(key int) bool {

	return m.containsR(m.root, key)
}

func (m *OrderedMap) containsR(nd *node, key int) bool {
	if nd == nil {
		return false
	}

	if key == nd.key {
		return true
	} else if key < nd.key {
		return m.containsR(nd.left, key)
	} else {
		return m.containsR(nd.right, key)
	}
}

func (m *OrderedMap) Size() int {
	return m.size
}

func (m *OrderedMap) ForEach(action func(int, int)) {

	m.forEachR(m.root, action)
}

func (m *OrderedMap) forEachR(nd *node, action func(int, int)) {
	if nd == nil {
		return
	}

	m.forEachR(nd.left, action)
	action(nd.key, nd.value)
	m.forEachR(nd.right, action)
}

func TestCircularQueue(t *testing.T) {
	data := NewOrderedMap()

	assert.Zero(t, data.Size())

	data.Insert(10, 10)
	data.Insert(5, 5)
	data.Insert(15, 15)
	data.Insert(2, 2)
	data.Insert(4, 4)
	data.Insert(12, 12)
	data.Insert(14, 14)

	assert.Equal(t, 7, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(3))
	assert.False(t, data.Contains(13))

	var keys []int
	expectedKeys := []int{2, 4, 5, 10, 12, 14, 15}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))

	data.Erase(15)
	data.Erase(14)
	data.Erase(2)

	assert.Equal(t, 4, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(2))
	assert.False(t, data.Contains(14))

	keys = nil
	expectedKeys = []int{4, 5, 10, 12}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))
}

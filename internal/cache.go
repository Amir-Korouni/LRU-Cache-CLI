package cache

// Define Object | Class in golang
type Cache struct {
	Capacity int
	Items    map[string]*Node
	List     *DoublyLinkedList
}

func NewCache(capacity int) *Cache {
	if capacity <= 0 {
		return nil
	}

	items := make(map[string]*Node)
	list := &DoublyLinkedList{}
	cache := &Cache{
		Capacity: capacity,
		Items:    items,
		List:     list,
	}

	return cache
}

// c here is a method receiver. point to current instance of cache object.
func (c *Cache) Set(key, value string) {
	node, exists := c.Items[key]

	// if exists is true, we should modify latest node value.
	if exists {
		node.Value = value
		c.List.MoveToFront(node)
		return
	}

	// if node was not exist, we should create a Node.
	node = &Node{
		Key:   key,
		Value: value,
	}

	c.Items[key] = node
	c.List.PushFront(node)

	if c.List.Len > c.Capacity {
		removedNode := c.List.RemoveTail()
		delete(c.Items, removedNode.Key)
	}
}

func (c *Cache) Get(key string) (string, bool) {
	// With using Node, find key in the hashmap
	node, exist := c.Items[key] //Get live state of that key

	if !exist {
		return "", false
	}

	c.List.MoveToFront(node)
	return node.Value, true
}

func (c *Cache) Delete(key string) (string, bool) {
	node, exist := c.Items[key]

	if !exist {
		return "", false
	}

	c.List.Remove(node)  // Remove it from the doubly linked list in Cache
	delete(c.Items, key) // Remove it from the hashmap

	return node.Value, true
}

func (c *Cache) Clear() {
	clear(c.Items)

	c.List.Head = nil
	c.List.Tail = nil
	c.List.Len = 0
}

type CacheStats struct {
	Capacity       int
	CurrentSize    int
	AvailableSpace int
}

func (c *Cache) State() CacheStats {
	currentSize := len(c.Items)

	return CacheStats{
		Capacity:       c.Capacity,
		CurrentSize:    currentSize,
		AvailableSpace: c.Capacity - currentSize,
	}
}

type CacheEntryStruct struct {
	Key      string
	Value    string
	Position string
}

func (c *Cache) Entries() []CacheEntryStruct {
	var entries []CacheEntryStruct

	current := c.List.Head

	for current != nil {
		position := "Unknown"

		if current == c.List.Head && current == c.List.Tail {
			position = "MRU/LRU"
		} else if current == c.List.Head {
			position = "MRU"
		} else if current == c.List.Tail {
			position = "LRU"
		}

		entry := CacheEntryStruct{
			Key:      current.Key,
			Value:    current.Value,
			Position: position,
		}

		entries = append(entries, entry)

		current = current.Next
	}

	return entries
}

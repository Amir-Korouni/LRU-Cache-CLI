package cache

type Cache struct {
    Capacity int
    Items    map[string]*Node
    List     *DoublyLinkedList
}

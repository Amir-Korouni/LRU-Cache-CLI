
package cache

type Node struct {
    Key   string
    Value string
    Next  *Node
    Prev  *Node
}

type DoublyLinkedList struct {
    Head *Node
    Tail *Node
    Len  int
}

func (l *DoublyLinkedList) PushFront(node *Node) {
    if l == nil || node == nil {
        return
    }

    node.Prev = nil
    node.Next = l.Head

    if l.Head != nil {
        l.Head.Prev = node
    } else {
        l.Tail = node
    }

    l.Head = node
    l.Len++
}

func (l *DoublyLinkedList) Remove(node *Node) {
    if l == nil || node == nil {
        return
    }

    if node.Prev != nil {
        node.Prev.Next = node.Next
    } else {
        l.Head = node.Next
    }

    if node.Next != nil {
        node.Next.Prev = node.Prev
    } else {
        l.Tail = node.Prev
    }

    node.Prev = nil
    node.Next = nil

    l.Len--
}

func (l *DoublyLinkedList) RemoveTail() *Node {
    if l == nil || l.Tail == nil {
        return nil
    }

    removedNode := l.Tail

    if l.Tail.Prev == nil {
        l.Head = nil
        l.Tail = nil
    } else {
        l.Tail = removedNode.Prev
        l.Tail.Next = nil
    }

    removedNode.Prev = nil
    removedNode.Next = nil

    l.Len--

    return removedNode
}

func (l *DoublyLinkedList) MoveToFront(node *Node) {
    if l == nil || node == nil || l.Head == node {
        return
    }

    l.Remove(node)

    l.PushFront(node)
}

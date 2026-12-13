
package cache

import "testing"

/** 
این تست چند چیز را بررسی می‌کند:
- آیا B واقعاً Head شده؟
- آیا A همچنان Tail است؟
- آیا طول لیست ۲ است؟
- آیا ارتباط دوطرفه Nodeها درست است؟
*/

func TestPushFront(t *testing.T) {
    list := &DoublyLinkedList{}

    a := &Node{Key: "A", Value: "100"}
    b := &Node{Key: "B", Value: "200"}

    list.PushFront(a)
    list.PushFront(b)

    // بررسی Head
    if list.Head != b {
        t.Error("Expected B to be Head")
    }

    // بررسی Tail
    if list.Tail != a {
        t.Error("Expected A to be Tail")
    }

    // بررسی طول لیست
    if list.Len != 2 {
        t.Errorf("Expected Len = 2, got %d", list.Len)
    }

    // بررسی ارتباط Nodeها
    if list.Head.Next != list.Tail {
        t.Error("Head.Next should point to Tail")
    }

    if list.Tail.Prev != list.Head {
        t.Error("Tail.Prev should point to Head")
    }
}

func TestRemove(t *testing.T) {
    list := &DoublyLinkedList{}

    c := &Node{Key: "A", Value: "100"}
    d := &Node{Key: "B", Value: "200"}

    list.PushFront(c)
    list.PushFront(d)

    list.Remove(c)

    if list.Tail == c {
        t.Error("Expected C to be removed from Tail")
    }

    if list.Head != d {
        t.Error("Expected D to be Head")
    }

    if list.Tail != d {
        t.Error("Expected D to be Tail")
    }

    if list.Len != 1 {
        t.Errorf("Expected Len = 1, got %d", list.Len)
    }
}


func TestRemoveHead(t *testing.T) {
    list := &DoublyLinkedList{}

    g := &Node{Key: "A", Value: "100"}
    h := &Node{Key: "B", Value: "200"}

    list.PushFront(g) // Second element
    list.PushFront(h) // First element (Head)

    list.Remove(h)

    // After removing H, G must become Head.
    if list.Head != g {
        t.Error("Expected A to be Head")
    }

    // The remaining node must also be Tail.
    if list.Tail != g {
        t.Error("Expected A to be Tail")
    }

    if list.Len != 1 {
        t.Errorf("Expected Len = 1, got %d", list.Len)
    }

    // The new Head must not have a previous node.
    if list.Head.Prev != nil {
        t.Error("Expected Head.Prev to be nil")
    }
}

func TestRemoveMiddle(t *testing.T) {
    list := &DoublyLinkedList{}

    e := &Node{Key: "A", Value: "100"}
    f := &Node{Key: "B", Value: "200"}
    g := &Node{Key: "C", Value: "300"}

    list.PushFront(e) // Third element (Tail)
    list.PushFront(f) // Second element (Middle)
    list.PushFront(g) // First element (Head)

    // Initial: G <-> F <-> E
    list.Remove(f)

    // Expected: G <-> E

    if list.Head != g {
        t.Error("G is not Head")
    }

    if list.Tail != e {
        t.Error("E is not Tail")
    }

    if list.Len != 2 {
        t.Errorf("Expected Len = 2, got %d", list.Len)
    }

    // G.Next must point directly to E.
    if list.Head.Next != e {
        t.Error("Expected Head.Next to point to E")
    }

    // E.Prev must point directly to G.
    if list.Tail.Prev != g {
        t.Error("Expected Tail.Prev to point to G")
    }

    // Removed node must be detached.
    if f.Next != nil || f.Prev != nil {
        t.Error("Removed node still has references to other nodes")
    }
}

func TestRemoveTail(t *testing.T) {
    list := &DoublyLinkedList{}

    w := &Node{Key: "A", Value: "100"}
    x := &Node{Key: "B", Value: "200"}
    y := &Node{Key: "C", Value: "300"}

    list.PushFront(w) // Last element (Tail)
    list.PushFront(x) // Second element
    list.PushFront(y) // First element (Head)

    // Initial: Y <-> X <-> W

    removed := list.RemoveTail()

    // Expected: Y <-> X

    if removed != w {
        t.Error("Expected W to be removed")
    }

    if list.Head != y {
        t.Error("Y is not Head")
    }

    if list.Tail != x {
        t.Error("Expected X to be the new Tail")
    }

    if list.Len != 2 {
        t.Errorf("Expected Len = 2, got %d", list.Len)
    }

    // New Tail must not have a Next node.
    if list.Tail.Next != nil {
        t.Error("Expected Tail.Next to be nil")
    }

    // Removed node must be detached.
    if w.Next != nil || w.Prev != nil {
        t.Error("Removed node still has references to other nodes")
    }
}

func TestMoveToFront(t *testing.T) {
    list := &DoublyLinkedList{}

    k := &Node{Key: "A", Value: "100"}
    l := &Node{Key: "B", Value: "200"}
    m := &Node{Key: "C", Value: "300"}

    list.PushFront(k) // (Tail)
    list.PushFront(l) // element
    list.PushFront(m) // (Head)

    // move l to front
    list.MoveToFront(l)

    if list.Head != l {
        t.Error("Have an error to moving l to front")
    }

    if list.Tail != k {
        t.Error("k is not our Tail element.")
    }

    if list.Head.Next != m {
        t.Error("Expected M to be the second element")
    }

    if list.Len != 3 {
        t.Errorf("Expected Len = 3, got %d", list.Len)
    }

    if list.Head.Prev != nil {
        t.Error("Oh, our Head have a previouse element.")
    }

}

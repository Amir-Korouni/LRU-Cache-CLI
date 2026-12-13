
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

package day02

import "container/list"

type LinkedListHead struct {
	list *list.List
	head *list.Element
}

func (l *LinkedListHead) Init(values []any) *list.Element {
	l.list = list.New()
	for _, val := range values {
		l.list.PushBack(val)
	}
	return l.list.Front()
}

func (l *LinkedListHead) Next(elem *list.Element) *list.Element {
	return elem.Next() 
}

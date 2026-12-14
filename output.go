package main

import "fmt"

func PrintReply(r Reply) {
	fmt.Println(r.Text)
	fmt.Printf("blocked=%t human=%t\n", r.Blocked, r.NeedsHuman)
	for _, c := range r.Citations {
		fmt.Printf("%s.%s=%s\n", c.Key, c.Field, c.Value)
	}
}

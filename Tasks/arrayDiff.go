package main
import "fmt"
func ArrayDiff(a, b []int) (r []int) {
  m:=map[int]bool{}
  for _,v:=range b{
    m[v]=true
  }
  for _,v:=range a{
    if !m[v] {r=append(r,v)}
  }
  return // a-b
}

func main() {
  limit := 125
  r := make(int[], 5)
  res := 0
  for i := 0; i < limit; i++ {
    for j := 0; j < 5; j++ {
      
    }
  }
}
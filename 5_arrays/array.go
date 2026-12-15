package main

func main (){
  var a = [3]int{3,2,1};
  for i:=range a {
	a[i] *= 2
	println(a[i])
  }
  
}
package main
import "fmt"

func main(){
	const firstName string = "Jovan"
	const lastName = "Hermawan"
	
	// error
	// firstName = "Jojo"
	
	const(
		age = 20
		address = "malaka IV"
	)

	fmt.Println(firstName)
}
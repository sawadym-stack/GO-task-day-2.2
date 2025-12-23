package main

import (
	"fmt"
	"errors"
)


	func divide(a,b int)(int,error){
		if b==0{
			return 0,errors.New("cannot divide by zero")
		}
		return a/b ,nil
	}
    
    // func withdraw(balance,amount int)(int,error){
	// 	if amount>balance{
	// 		return balance,fmt.Errorf("Withdraw failed: amount %d is greater than balance %d",amount,balance)
	// 	}
	// 	return  balance-amount,nil
	// }

func main()  {
	// balance,err:=withdraw(1000,1500)
    result,err:=divide(10,0)

	if err!=nil{
		fmt.Println("error:",err)
		return
	}
	fmt.Println(result)

}
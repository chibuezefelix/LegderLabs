package main

import(

	"fmt"
	"os"
	"github.com/chibuezefelix/ledgerlab/internal/wc"
)

func main(){
	if len(os.Args) == 1 {
		c,err := wc.Count(os.Stdin)
		if err !=nil{
			fmt.Fprintln(os.Stderr, "wc:", err)
			os.Exit(1)
		}
		printCounts(c, "")
		return
	}
	failed :=false
	for _, name := range os.Args[1:]{
		c,err := countFile(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, "wc:", err)
			failed = true
			continue
		}
		printCounts(c,name)
	}
	if(failed){
		os.Exit(1)
	}
}
 func printCounts(c wc.Counts , name string){
   fmt.Printf("%8d %8d %8d", c.Lines, c.Words, c.Bytes)
   if name != ""{
	fmt.Printf(" %s", name)
   }
   fmt.Println()
 }

 func countFile( name string) (wc.Counts,error){
	f,err := os.Open(name)
	if err !=nil {
		return  wc.Counts{},err
	}
	defer f.Close()
	return  wc.Count(f)
 }
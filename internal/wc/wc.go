 package wc 
  import (
	"bufio"
	"io"
	"unicode"
  )

  // counts holds the total for one input

type Counts struct{
	Lines int
	Words int
	Bytes int
}

 // Count reads r to the end and returns its line , word and byte totals

 func Count(r io.Reader) (Counts, error){

	var c Counts // zero value all fields start at 0
	inWord := false
	br := bufio.NewReader(r)
	for {
		ch,size, err := br.ReadRune()
		if err == io.EOF{
			break
		}
		if err != nil{
			return  c , err
		}
		c.Bytes += size
		if ch == '\n'{
			c.Lines ++
		}
		if unicode.IsSpace(ch){
			inWord = false
		}else if !inWord{
			inWord = true
			c.Words ++
		
		}
	}
	return  c , nil
 }
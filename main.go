package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
var Ascii=[]string{}
func main() {
	args := os.Args[1:]
	if len(args) == 1 {
		options := strings.Split(args[0], "=")
		if len(options) != 2 || options[0] != "--reverse" || len(strings.Split(options[1], ".")) != 2 || strings.Split(options[1], ".")[1] != "txt" {
			Error(nil, "some think wrong with the file")
		}
		data, errr := os.Open(options[1])
		Error(errr, "")
		scannnerfile:=bufio.NewScanner(data)

		// fmt.Println(string(scannnerfile.Bytes()) )
		// if string(scannnerfile.Bytes())=="" {
		// 	Error(nil, "The file is empty ")
		// }
		scannnerfile.Split(bufio.ScanLines)
		str := ""
		line:=0
		for scannnerfile.Scan(){
			// fmt.Println([]byte(scannnerfile.Text()))
			if scannnerfile.Text()==""{
				str+="\\n"
			}else{
				Ascii =append(Ascii,scannnerfile.Text() ) 
				line++
				if line==8{
					if str!=""{
						str+="\\n"
					}
					if !VErifLen(Ascii){
						Error(nil,"Problem in asci caracter")
					}
					sss:=strings.Join(Ascii,"\n")
					_ss:=FormatString(sss)
					if _ss==""{
						Error(nil,"Problem in asci caracter")
					}
					str += _ss
					Ascii=[]string{}
					line=0
				}
			}
		}
		if line!=0{
			Error(nil,"Problem in asci caracter")
		}
		if str=="" {
			Error(nil, "The file is empty ")
		}
		fmt.Println(str)
		data.Close()
	} else {
		Error(nil, "Usage: go run . [OPTION] \n \n EX: go run . --reverse=<fileName>")
	}
}

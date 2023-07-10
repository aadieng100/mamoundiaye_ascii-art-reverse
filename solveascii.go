package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

// ************************THIS FONCTION HELPE TO FORMATE THE STRING******************************************
func FormatString(s string) string {
	str := ""
	var TabAscii = []string{}
	_TabAsciiArt := strings.Split(s, "\n")
	tab := GetAscii(_TabAsciiArt, 0, 0, TabAscii)
	str = Getstring(tab)
	return str
}

//*************************FUNCTION FOR PARSE THE STRING IN DIFFERENTE LETTER ASCII ART **********************
func GetAscii(_TabAsciiArt []string, _i, i int, TabAscii []string) []string {
	if i >= len(_TabAsciiArt[0]) {
		return TabAscii
	} else {
		is := false
		for j := 0; j < 8; j++ {
			if _TabAsciiArt[j][i] == ' ' {
				is = true
			} else {
				is = false
				break
			}
		}
		if is {
			tab := []string{}
			for y := 0; y < 8; y++ {
				tab = append(tab, _TabAsciiArt[y][_i:i+1])
			}
			TabAscii = append(TabAscii, strings.Join(tab, "\n"))
			_i = i + 1
		}
		return GetAscii(_TabAsciiArt, _i, i+1, TabAscii)
	}
}

//*********************this function get the correspondante string for the ascii art ***********************
func Getstring(tab []string) string {
	str := ""
	data, err := ioutil.ReadFile("standard.txt")
	Error(err, "")
	_acsiiArts := strings.Split(string(data[1:]), "\n\n")
	for i := 0; i < len(tab); i++ {
		for j, f := range _acsiiArts {
			if tab[i] == f {
				str += string(rune(j + 32))
				break
			}
		}
		if i+5 < len(tab) && tab[i] == " \n \n \n \n \n \n \n " && tab[i+1] == " \n \n \n \n \n \n \n " && tab[i+2] == " \n \n \n \n \n \n \n " && tab[i+3] == " \n \n \n \n \n \n \n " && tab[i+4] == " \n \n \n \n \n \n \n " && tab[i+5] == " \n \n \n \n \n \n \n " {
			str += " "
			i += 5
		}
	}

	return str
}

//******************ERROR MANAGE ****************************************************
func Error(err error, er string) {
	if err != nil {
		fmt.Println("\033[31m", err, "\033[0m")
		os.Exit(0)
	} else if er != "" {
		fmt.Println("\033[31m", er, "\033[0m")
		os.Exit(0)
	}
}

//
func VErifLen(tab []string) bool{
	if tab!=nil{
		l:=len(tab[0])
		for _, v := range tab {
			if l!=len(v){
				return false
			}
		}
		return true
	}
	return false
}

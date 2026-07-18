package main

import (
	"log"
	"os"
	"strconv"

	"github.com/PuerkitoBio/goquery"
)

func main() {
	modList, err := htmlParse()
	if err != nil {
		log.Fatal("htmlのパースに失敗したみたいなのです: ", err)
	}

}

func htmlParse() ([]string, error) {
	file, err := os.Open("list.html")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	doc, err := goquery.NewDocumentFromReader(file)
	var modList []string
	if err != nil {
		return nil, err
	}
	doc.Find("[data-type='DisplayName']").Each(func (i int, s *goquery.Selection) {
		log.Println(s.Text())
		modList = append(modList, strconv.Itoa(i), s.Text())
	})
	return modList, nil
}

package main

import (
	"encoding/csv"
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
	
	err = csvExport(modList)
	if err != nil {
		log.Fatal("csvへの書き出し二失敗したみたいなのです", err)
	}

}

func htmlParse() ([][]string, error) {
	file, err := os.Open("list.html")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	doc, err := goquery.NewDocumentFromReader(file)
	var modLists [][]string
	if err != nil {
		return nil, err
	}
	doc.Find("[data-type='DisplayName']").Each(func (i int, s *goquery.Selection) {
		log.Println(i, s.Text())
		modLists = append(modLists, []string{strconv.Itoa(i), s.Text()})
	})
	return modLists, nil
}

func csvExport(data [][]string) error {
	out, err := os.Create("output.csv")
	if err != nil {
		return err
	}
	defer out.Close()

	writer := csv.NewWriter(out)
	defer writer.Flush()

	// Header
	err = writer.Write([]string{"Index", "ModName"})
	if err != nil {
		return err
	}

	for _, row := range data {
		err = writer.Write(row)
		if err != nil {
			return err
		}
	}
	return nil
}

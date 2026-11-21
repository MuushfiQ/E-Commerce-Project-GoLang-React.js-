package database

import (
	//"fmt"
	"strconv"
)

var productList []Products

type Products struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgUrl      string  `json:"imgUrl"`
	VideoUrl    string  `json:"VideoUrl"`
}

func Store(p Products) Products {
	p.ID = len(productList) + 1
	productList = append(productList, p)
	return p
}
func List() []Products {
	return productList
}

func Get(productsID int) *Products {
	for _, products := range productList {
		if products.ID == productsID {
			return &products
		}
	}
	return nil
}
func Update(product Products) *Products {
	for id, p := range productList {
		if product.ID == p.ID {
			productList[id] = product
			return &productList[id]
		}
	}
	return nil
}

func Delete(productID int) {
	var tempList []Products
	for _, P := range productList {
		if P.ID != productID {
			tempList = append(tempList, P)
		}
	}
	productList = tempList
}

func ProductsHandler() {
	prd1 := Products{
		ID:          1,
		Title:       "EX PORN STAR",
		Description: "My Beautiful",
		Price:       10.103,
		ImgUrl:      "https://cdni.pornpics.com/1280/7/171/55215255/55215255_044_4682.jpg",
		VideoUrl:    "https://abxxx.com/embed/125662/",
	}
	prd2 := Products{
		ID:          2,
		Title:       "Sunny leone",
		Description: "A Great MalKhor",
		Price:       20.103,
		ImgUrl:      "https://live.staticflickr.com/3836/14579414652_9c78ec02f3_z.jpg",
		VideoUrl:    "https://video-cf.xhcdn.com/xGWcAfxvtAY5uakXemmDCzL7Nx%2FGgesbwluxIwQzOKw%3D/87/1776913200/media=hls4/multi=256x144:144p:,426x240:240p:,854x480:480p:,1280x720:720p:/017/526/541/720p.av1.mp4.m3u8",
	}
	prd3 := Products{
		ID:          3,
		Title:       "Jia Lissa",
		Description: "With Choto Porn Starts",
		Price:       20.103,
		ImgUrl:      "https://img1.hotnessrater.com/6879048/jia-lissa-lingerie.jpg?w=4000&h=6000",
		VideoUrl:    "https://video-cf.xhcdn.com/nv0x0MH%2B49dG7ZbyRJ8SMdhcd1rW2d%2BZtvksbsJnESE%3D/104/1776913200/media=hls4/multi=256x144:144p:,426x240:240p:,854x480:480p:,1280x720:720p:,1920x1080:1080p:/024/094/152/1080p.av1.mp4.m3u8",
	}
	prd4 := Products{
		ID:          4,
		Title:       "Jia Lissa",
		Description: "With Choto Porn Starts",
		Price:       20.103,
		ImgUrl:      "https://cdn.elitebabes.com/content/180441/0002-10.jpg",
		VideoUrl:    "https://cdn.pcdn.cloudswitches.com/porntrex/zady/3079000/3079450/3079450.mp4?expires=1776919308&md5=Kd_DMm7Mqenk6vcm72AGxA",
	}
	prd5 := Products{
		ID:          5,
		Title:       "Jia Lissa",
		Description: "With Choto Porn Start s",
		Price:       20.103,
		ImgUrl:      "https://cdni.pornpics.com/1280/7/372/15388937/15388937_079_1bfc.jpg",
		VideoUrl:    "https://cdn.pcdn.cloudswitches.com/porntrex/00301/2059000/2059461/2059461.mp4?expires=1776919225&md5=BkMt7A1Tr9wqdaZvY2uRow",
	}

	productList = append(productList, prd1)
	productList = append(productList, prd2)
	productList = append(productList, prd3)
	productList = append(productList, prd4)
	productList = append(productList, prd5)

	// !!!!---NO MORE SUFFERINGS ---!!!!!
	PrdMaker("https://cdn.pcdn.cloudswitches.com/porntrex/01001/2830000/2830756/2830756.mp4?expires=1776916619&md5=ZE6n6I__K-yiKXKq8NnVwg", "https://cdn.pcdn.cloudswitches.com/porntrex/venice/3139000/3139658/3139658_720p.mp4?expires=1777505319&md5=WF0FjEKyf4e3wfiVPycCtQ")
	//fmt.Println(productList)
}

func PrdMaker(vUrl ...string) {
	var imgUrl, VideoUrl string

	for _, v := range vUrl {
		imgUrl = "No Need"
		VideoUrl = v
		ID := len(productList) + 1
		stringConvert := strconv.Itoa(ID)
		Title := "Jia Lissa " + stringConvert
		Description := "She is a Russian Bold Beauty" + stringConvert
		Price := 10 + float64(ID)
		prd := Products{
			ID:          ID,
			Title:       Title,
			Description: Description,
			Price:       Price,
			ImgUrl:      imgUrl,
			VideoUrl:    VideoUrl,
		}
		productList = append(productList, prd)
	}

}

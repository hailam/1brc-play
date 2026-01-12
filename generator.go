package main

import (
	"bufio"
	"io"
	"os"
	"runtime"
	"sync"
)

// Station data with pre-computed name bytes and mean temperature
type StationData struct {
	Name     []byte
	MeanTemp int // mean temperature * 10
}

// Pre-computed station data
var stations = []StationData{
	{[]byte("Abha"), 182}, {[]byte("Abidjan"), 260}, {[]byte("Abéché"), 294},
	{[]byte("Accra"), 265}, {[]byte("Addis Ababa"), 160}, {[]byte("Adelaide"), 173},
	{[]byte("Aden"), 293}, {[]byte("Ahvaz"), 254}, {[]byte("Albuquerque"), 140},
	{[]byte("Alexandra"), 110}, {[]byte("Alexandria"), 200}, {[]byte("Algiers"), 181},
	{[]byte("Alice Springs"), 210}, {[]byte("Almaty"), 100}, {[]byte("Amsterdam"), 102},
	{[]byte("Anadyr"), -65}, {[]byte("Anchorage"), 29}, {[]byte("Andorra la Vella"), 97},
	{[]byte("Ankara"), 120}, {[]byte("Antananarivo"), 175}, {[]byte("Antsiranana"), 251},
	{[]byte("Arkhangelsk"), 10}, {[]byte("Ashgabat"), 170}, {[]byte("Asmara"), 156},
	{[]byte("Assab"), 305}, {[]byte("Astana"), 35}, {[]byte("Athens"), 194},
	{[]byte("Atlanta"), 170}, {[]byte("Auckland"), 151}, {[]byte("Austin"), 206},
	{[]byte("Baghdad"), 228}, {[]byte("Baguio"), 196}, {[]byte("Baku"), 150},
	{[]byte("Baltimore"), 130}, {[]byte("Bamako"), 278}, {[]byte("Bangkok"), 289},
	{[]byte("Bangui"), 260}, {[]byte("Banjul"), 260}, {[]byte("Barcelona"), 182},
	{[]byte("Bata"), 250}, {[]byte("Batumi"), 142}, {[]byte("Beijing"), 128},
	{[]byte("Beirut"), 209}, {[]byte("Belgrade"), 128}, {[]byte("Belize City"), 265},
	{[]byte("Benghazi"), 196}, {[]byte("Bergen"), 78}, {[]byte("Berlin"), 102},
	{[]byte("Bilbao"), 145}, {[]byte("Birao"), 267}, {[]byte("Bishkek"), 118},
	{[]byte("Bissau"), 270}, {[]byte("Blantyre"), 223}, {[]byte("Bloemfontein"), 156},
	{[]byte("Boise"), 116}, {[]byte("Bordeaux"), 142}, {[]byte("Bosaso"), 300},
	{[]byte("Boston"), 108}, {[]byte("Bouaké"), 261}, {[]byte("Bratislava"), 105},
	{[]byte("Brazzaville"), 253}, {[]byte("Bridgetown"), 270}, {[]byte("Brisbane"), 212},
	{[]byte("Brussels"), 103}, {[]byte("Bucharest"), 107}, {[]byte("Budapest"), 117},
	{[]byte("Bujumbura"), 237}, {[]byte("Bulawayo"), 189}, {[]byte("Burnie"), 130},
	{[]byte("Busan"), 150}, {[]byte("Cabo San Lucas"), 239}, {[]byte("Cairns"), 258},
	{[]byte("Cairo"), 218}, {[]byte("Calgary"), 42}, {[]byte("Canberra"), 132},
	{[]byte("Cape Town"), 167}, {[]byte("Casablanca"), 176}, {[]byte("Cayenne"), 270},
	{[]byte("Charlotte"), 161}, {[]byte("Chiang Mai"), 257}, {[]byte("Chicago"), 99},
	{[]byte("Chihuahua"), 186}, {[]byte("Chittagong"), 259}, {[]byte("Chișinău"), 102},
	{[]byte("Christchurch"), 123}, {[]byte("City of San Marino"), 116}, {[]byte("Colombo"), 277},
	{[]byte("Columbus"), 116}, {[]byte("Conakry"), 266}, {[]byte("Copenhagen"), 90},
	{[]byte("Cotonou"), 272}, {[]byte("Cracow"), 97}, {[]byte("Da Lat"), 178},
	{[]byte("Da Nang"), 258}, {[]byte("Dakar"), 243}, {[]byte("Dallas"), 190},
	{[]byte("Damascus"), 170}, {[]byte("Dampier"), 265}, {[]byte("Dar es Salaam"), 258},
	{[]byte("Darwin"), 278}, {[]byte("Denpasar"), 238}, {[]byte("Denver"), 103},
	{[]byte("Detroit"), 100}, {[]byte("Dhaka"), 259}, {[]byte("Dikson"), -111},
	{[]byte("Dili"), 268}, {[]byte("Djibouti"), 299}, {[]byte("Dodoma"), 228},
	{[]byte("Dolisie"), 240}, {[]byte("Dubai"), 269}, {[]byte("Dublin"), 98},
	{[]byte("Dunedin"), 112}, {[]byte("Durban"), 207}, {[]byte("Dushanbe"), 148},
	{[]byte("Edinburgh"), 92}, {[]byte("Edmonton"), 41}, {[]byte("El Paso"), 183},
	{[]byte("Entebbe"), 210}, {[]byte("Erbil"), 195}, {[]byte("Erzurum"), 50},
	{[]byte("Fairbanks"), -23}, {[]byte("Fianarantsoa"), 175}, {[]byte("Flores"), 217},
	{[]byte("Frankfurt"), 103}, {[]byte("Fresno"), 179}, {[]byte("Fukuoka"), 172},
	{[]byte("Gaborone"), 213}, {[]byte("Gabès"), 197}, {[]byte("Gagnoa"), 260},
	{[]byte("Gangtok"), 150}, {[]byte("Garissa"), 294}, {[]byte("Garoua"), 283},
	{[]byte("George Town"), 279}, {[]byte("Ghanzi"), 216}, {[]byte("Gjoa Haven"), -144},
	{[]byte("Guadalajara"), 208}, {[]byte("Guangzhou"), 227}, {[]byte("Guatemala City"), 204},
	{[]byte("Halifax"), 75}, {[]byte("Hamburg"), 97}, {[]byte("Hamilton"), 137},
	{[]byte("Hanga Roa"), 206}, {[]byte("Hanoi"), 236}, {[]byte("Harare"), 184},
	{[]byte("Harbin"), 50}, {[]byte("Hargeisa"), 219}, {[]byte("Hat Yai"), 270},
	{[]byte("Havana"), 253}, {[]byte("Helsinki"), 56}, {[]byte("Heraklion"), 189},
	{[]byte("Hiroshima"), 164}, {[]byte("Ho Chi Minh City"), 279}, {[]byte("Hobart"), 128},
	{[]byte("Hong Kong"), 232}, {[]byte("Honiara"), 268}, {[]byte("Honolulu"), 258},
	{[]byte("Houston"), 209}, {[]byte("Ifrane"), 114}, {[]byte("Indianapolis"), 118},
	{[]byte("Iqaluit"), -93}, {[]byte("Irkutsk"), 10}, {[]byte("Istanbul"), 138},
	{[]byte("Jacksonville"), 205}, {[]byte("Jakarta"), 268}, {[]byte("Jayapura"), 271},
	{[]byte("Jerusalem"), 184}, {[]byte("Johannesburg"), 159}, {[]byte("Jos"), 226},
	{[]byte("Juba"), 278}, {[]byte("Kabul"), 124}, {[]byte("Kampala"), 201},
	{[]byte("Kandi"), 279}, {[]byte("Kankan"), 263}, {[]byte("Kano"), 263},
	{[]byte("Kansas City"), 126}, {[]byte("Karachi"), 260}, {[]byte("Karonga"), 246},
	{[]byte("Kathmandu"), 183}, {[]byte("Khartoum"), 298}, {[]byte("Kiev"), 84},
	{[]byte("Kigali"), 190}, {[]byte("Kinshasa"), 253}, {[]byte("Kolkata"), 268},
	{[]byte("Kuala Lumpur"), 278}, {[]byte("Kumasi"), 261}, {[]byte("Kunming"), 158},
	{[]byte("Kuopio"), 35}, {[]byte("Kuwait City"), 257}, {[]byte("Kyiv"), 84},
	{[]byte("Kyoto"), 158}, {[]byte("La Ceiba"), 265}, {[]byte("La Paz"), 84},
	{[]byte("Lagos"), 269}, {[]byte("Lahore"), 248}, {[]byte("Lake Havasu City"), 237},
	{[]byte("Lake Tekapo"), 87}, {[]byte("Las Palmas de Gran Canaria"), 212},
	{[]byte("Las Vegas"), 200}, {[]byte("Launceston"), 133}, {[]byte("Lhasa"), 78},
	{[]byte("Libreville"), 257}, {[]byte("Lisbon"), 172}, {[]byte("Livingstone"), 216},
	{[]byte("Ljubljana"), 106}, {[]byte("Lodwar"), 294}, {[]byte("Lomé"), 268},
	{[]byte("London"), 115}, {[]byte("Los Angeles"), 183}, {[]byte("Louisville"), 137},
	{[]byte("Luanda"), 257}, {[]byte("Lubumbashi"), 208}, {[]byte("Lusaka"), 198},
	{[]byte("Luxembourg City"), 94}, {[]byte("Lviv"), 76}, {[]byte("Lyon"), 124},
	{[]byte("Madrid"), 150}, {[]byte("Mahajanga"), 267}, {[]byte("Makassar"), 267},
	{[]byte("Makurdi"), 266}, {[]byte("Malabo"), 263}, {[]byte("Malé"), 282},
	{[]byte("Managua"), 272}, {[]byte("Manama"), 269}, {[]byte("Mandalay"), 280},
	{[]byte("Mango"), 283}, {[]byte("Manila"), 283}, {[]byte("Maputo"), 228},
	{[]byte("Marrakesh"), 196}, {[]byte("Marseille"), 158}, {[]byte("Maun"), 226},
	{[]byte("Medan"), 267}, {[]byte("Mek'ele"), 228}, {[]byte("Melbourne"), 155},
	{[]byte("Memphis"), 172}, {[]byte("Mexicali"), 235}, {[]byte("Mexico City"), 176},
	{[]byte("Miami"), 249}, {[]byte("Milan"), 133}, {[]byte("Milwaukee"), 89},
	{[]byte("Minneapolis"), 83}, {[]byte("Minsk"), 65}, {[]byte("Mogadishu"), 271},
	{[]byte("Mombasa"), 263}, {[]byte("Monaco"), 163}, {[]byte("Moncton"), 65},
	{[]byte("Monterrey"), 225}, {[]byte("Montreal"), 65}, {[]byte("Moscow"), 58},
	{[]byte("Mumbai"), 278}, {[]byte("Murmansk"), 5}, {[]byte("Muscat"), 280},
	{[]byte("Mzuzu"), 172}, {[]byte("N'Djamena"), 286}, {[]byte("Naha"), 232},
	{[]byte("Nairobi"), 179}, {[]byte("Nakhon Ratchasima"), 272}, {[]byte("Napier"), 145},
	{[]byte("Napoli"), 158}, {[]byte("Nashville"), 153}, {[]byte("Nassau"), 250},
	{[]byte("Ndola"), 202}, {[]byte("New Delhi"), 253}, {[]byte("New Orleans"), 208},
	{[]byte("New York City"), 128}, {[]byte("Ngaoundéré"), 222}, {[]byte("Niamey"), 296},
	{[]byte("Nicosia"), 196}, {[]byte("Nizhniy Novgorod"), 54}, {[]byte("Nouadhibou"), 214},
	{[]byte("Nouakchott"), 258}, {[]byte("Novosibirsk"), 18}, {[]byte("Nuuk"), -14},
	{[]byte("Odesa"), 102}, {[]byte("Odessa"), 102}, {[]byte("Oklahoma City"), 159},
	{[]byte("Omaha"), 108}, {[]byte("Oranjestad"), 280}, {[]byte("Oslo"), 58},
	{[]byte("Ottawa"), 65}, {[]byte("Ouagadougou"), 286}, {[]byte("Ouarzazate"), 186},
	{[]byte("Oulu"), 27}, {[]byte("Palembang"), 276}, {[]byte("Palermo"), 181},
	{[]byte("Palm Springs"), 241}, {[]byte("Palmas"), 267}, {[]byte("Panama City"), 280},
	{[]byte("Parakou"), 269}, {[]byte("Paris"), 122}, {[]byte("Penticton"), 94},
	{[]byte("Perth"), 186}, {[]byte("Petropavlovsk-Kamchatsky"), 14},
	{[]byte("Philadelphia"), 130}, {[]byte("Phnom Penh"), 285}, {[]byte("Phoenix"), 237},
	{[]byte("Pittsburgh"), 107}, {[]byte("Podgorica"), 155}, {[]byte("Pointe-Noire"), 260},
	{[]byte("Pontianak"), 277}, {[]byte("Port Moresby"), 268}, {[]byte("Port Sudan"), 285},
	{[]byte("Port Vila"), 243}, {[]byte("Port-Gentil"), 260}, {[]byte("Portland"), 128},
	{[]byte("Porto"), 153}, {[]byte("Prague"), 85}, {[]byte("Praia"), 245},
	{[]byte("Pretoria"), 184}, {[]byte("Pyongyang"), 103}, {[]byte("Québec City"), 50},
	{[]byte("Quito"), 136}, {[]byte("Rabat"), 175}, {[]byte("Rangpur"), 249},
	{[]byte("Reykjavik"), 48}, {[]byte("Riga"), 62}, {[]byte("Riyadh"), 261},
	{[]byte("Rome"), 158}, {[]byte("Roseau"), 263}, {[]byte("Rostov-on-Don"), 98},
	{[]byte("Sacramento"), 164}, {[]byte("Saint Petersburg"), 54}, {[]byte("Saint-Pierre"), 55},
	{[]byte("Salt Lake City"), 117}, {[]byte("San Antonio"), 207}, {[]byte("San Diego"), 178},
	{[]byte("San Francisco"), 140}, {[]byte("San Jose"), 165}, {[]byte("San José"), 224},
	{[]byte("San Juan"), 265}, {[]byte("San Salvador"), 232}, {[]byte("Sana'a"), 200},
	{[]byte("Santiago"), 146}, {[]byte("Santo Domingo"), 259}, {[]byte("Sapporo"), 92},
	{[]byte("Sarajevo"), 100}, {[]byte("Saskatoon"), 25}, {[]byte("Seattle"), 112},
	{[]byte("Ségou"), 283}, {[]byte("Seoul"), 126}, {[]byte("Seville"), 192},
	{[]byte("Shanghai"), 167}, {[]byte("Singapore"), 270}, {[]byte("Skopje"), 124},
	{[]byte("Sochi"), 142}, {[]byte("Sofia"), 106}, {[]byte("Sokoto"), 286},
	{[]byte("Split"), 161}, {[]byte("St. John's"), 50}, {[]byte("St. Louis"), 139},
	{[]byte("Stockholm"), 65}, {[]byte("Surabaya"), 271}, {[]byte("Suva"), 253},
	{[]byte("Suwałki"), 72}, {[]byte("Sydney"), 178}, {[]byte("Tabora"), 231},
	{[]byte("Tabriz"), 128}, {[]byte("Taipei"), 232}, {[]byte("Tallinn"), 62},
	{[]byte("Tamale"), 278}, {[]byte("Tamanrasset"), 216}, {[]byte("Tampa"), 228},
	{[]byte("Tashkent"), 147}, {[]byte("Tbilisi"), 128}, {[]byte("Tegucigalpa"), 216},
	{[]byte("Tehran"), 172}, {[]byte("Tel Aviv"), 201}, {[]byte("Thessaloniki"), 161},
	{[]byte("Thiès"), 241}, {[]byte("Tijuana"), 178}, {[]byte("Timbuktu"), 280},
	{[]byte("Tirana"), 152}, {[]byte("Toamasina"), 237}, {[]byte("Tokyo"), 158},
	{[]byte("Toliara"), 244}, {[]byte("Toluca"), 126}, {[]byte("Toronto"), 94},
	{[]byte("Tripoli"), 201}, {[]byte("Tromsø"), 28}, {[]byte("Tucson"), 208},
	{[]byte("Tunis"), 184}, {[]byte("Ulaanbaatar"), -7}, {[]byte("Upington"), 203},
	{[]byte("Vaduz"), 103}, {[]byte("Valencia"), 186}, {[]byte("Valletta"), 189},
	{[]byte("Vancouver"), 104}, {[]byte("Varanasi"), 259}, {[]byte("Venice"), 128},
	{[]byte("Veracruz"), 253}, {[]byte("Vienna"), 103}, {[]byte("Vientiane"), 259},
	{[]byte("Vilnius"), 62}, {[]byte("Virginia Beach"), 159}, {[]byte("Vladivostok"), 48},
	{[]byte("Warsaw"), 85}, {[]byte("Washington, D.C."), 148}, {[]byte("Wau"), 278},
	{[]byte("Wellington"), 129}, {[]byte("Whitehorse"), -7}, {[]byte("Wichita"), 138},
	{[]byte("Willemstad"), 280}, {[]byte("Winnipeg"), 30}, {[]byte("Wrocław"), 97},
	{[]byte("Xi'an"), 142}, {[]byte("Yakutsk"), -87}, {[]byte("Yangon"), 275},
	{[]byte("Yaoundé"), 237}, {[]byte("Yellowknife"), -43}, {[]byte("Yerevan"), 124},
	{[]byte("Yinchuan"), 93}, {[]byte("Zagreb"), 108}, {[]byte("Zanzibar City"), 260},
	{[]byte("Zürich"), 92},
}

// xorshift64 fast PRNG
type xorshift64 struct {
	state uint64
}

func newXorshift64(seed uint64) *xorshift64 {
	if seed == 0 {
		seed = 88172645463325252
	}
	return &xorshift64{state: seed}
}

func (x *xorshift64) next() uint64 {
	x.state ^= x.state << 13
	x.state ^= x.state >> 7
	x.state ^= x.state << 17
	return x.state
}

// Generate temperature with deviation around mean (-10 to +10 degrees)
func (x *xorshift64) genTemp(meanTemp int) int {
	// Generate value in range [-100, 100] (representing -10.0 to +10.0)
	deviation := int(x.next()%201) - 100
	return meanTemp + deviation
}

// genFormatTemp formats temperature*10 as bytes (e.g., -123 -> "-12.3")
func genFormatTemp(temp int, buf []byte) int {
	pos := 0
	if temp < 0 {
		buf[pos] = '-'
		pos++
		temp = -temp
	}

	if temp >= 1000 {
		buf[pos] = byte('0' + temp/1000)
		pos++
		temp %= 1000
		buf[pos] = byte('0' + temp/100)
		pos++
	} else if temp >= 100 {
		buf[pos] = byte('0' + temp/100)
		pos++
	} else {
		buf[pos] = '0'
		pos++
	}

	buf[pos] = '.'
	pos++
	buf[pos] = byte('0' + (temp/10)%10)
	pos++

	return pos
}

// GenerateFast generates measurement data with parallel workers
func GenerateFast(numRows int, w io.Writer) error {
	numWorkers := runtime.NumCPU()
	rowsPerWorker := numRows / numWorkers
	remainder := numRows % numWorkers

	// Use buffered writer
	bw := bufio.NewWriterSize(w, 16*1024*1024) // 16MB buffer

	// Channel for ordered output
	type chunk struct {
		idx  int
		data []byte
	}
	chunks := make(chan chunk, numWorkers)

	var wg sync.WaitGroup
	wg.Add(numWorkers)

	// Generate chunks in parallel
	for i := 0; i < numWorkers; i++ {
		go func(workerIdx int) {
			defer wg.Done()

			rows := rowsPerWorker
			if workerIdx < remainder {
				rows++
			}

			// Pre-allocate buffer (estimate ~30 bytes per row)
			buf := make([]byte, 0, rows*35)
			tempBuf := make([]byte, 8)

			rng := newXorshift64(uint64(workerIdx + 1))
			numStations := len(stations)

			for j := 0; j < rows; j++ {
				// Pick random station
				stationIdx := int(rng.next() % uint64(numStations))
				station := &stations[stationIdx]

				// Generate temperature
				temp := rng.genTemp(station.MeanTemp)

				// Append station name
				buf = append(buf, station.Name...)
				buf = append(buf, ';')

				// Format and append temperature
				n := genFormatTemp(temp, tempBuf)
				buf = append(buf, tempBuf[:n]...)
				buf = append(buf, '\n')
			}

			chunks <- chunk{idx: workerIdx, data: buf}
		}(i)
	}

	// Collect results
	go func() {
		wg.Wait()
		close(chunks)
	}()

	// Gather all chunks
	results := make([][]byte, numWorkers)
	for c := range chunks {
		results[c.idx] = c.data
	}

	// Write in order
	for i := 0; i < numWorkers; i++ {
		if _, err := bw.Write(results[i]); err != nil {
			return err
		}
	}

	return bw.Flush()
}

// GenerateFastToFile generates data directly to a file
func GenerateFastToFile(numRows int, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	return GenerateFast(numRows, f)
}
